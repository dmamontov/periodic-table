package cli

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/dmamontov/periodic-table/apps/backend/internal/cli/deps"
	"github.com/dmamontov/periodic-table/apps/backend/internal/config"
	"github.com/dmamontov/periodic-table/apps/backend/internal/delivery/rpctransport"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	"github.com/dmamontov/periodic-table/apps/backend/migrations"
	"github.com/spf13/cobra"
)

func New(logger *slog.Logger) *cobra.Command {
	root := &cobra.Command{Use: "periodic", SilenceUsage: true, SilenceErrors: true}
	root.AddCommand(&cobra.Command{
		Use: "serve", Short: "Serve the public catalog", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return withStore(cmd.Context(), func(stores deps.Stores) error {
				return serve(cmd.Context(), stores, logger)
			})
		},
	}, newMigrateCommand())
	root.AddCommand(newSitemapCommand(), newCollectionCommand(), newWishlistCommand())

	return root
}

func migrateUp(ctx context.Context, mediaDir string) error {
	return withStore(ctx, func(stores deps.Stores) error {
		if err := migrations.Apply(ctx, stores.Pool, 0); err != nil {
			return err
		}

		return stores.CatalogUseCase.InstallReference(ctx, mediaDir)
	})
}

func newMigrateCommand() *cobra.Command {
	up := func(cmd *cobra.Command, _ []string) error {
		return migrateUp(cmd.Context(), referenceDirectory())
	}
	cmd := &cobra.Command{Use: "migrate", Short: "Apply migrations and install public media", Args: cobra.NoArgs, RunE: up}
	cmd.AddCommand(&cobra.Command{Use: "up", Short: "Apply pending SQL migrations and verify public media", Args: cobra.NoArgs, RunE: up})
	cmd.AddCommand(&cobra.Command{
		Use: "down", Short: "Roll back one SQL migration", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()

			pool, err := deps.OpenPool(ctx)
			if err != nil {
				return err
			}
			defer pool.Close()

			return migrations.Apply(ctx, pool, -1)
		},
	})

	return cmd
}

func withStore(ctx context.Context, run func(deps.Stores) error) error {
	stores, err := deps.OpenStores(ctx)
	if err != nil {
		return err
	}
	defer stores.Pool.Close()

	return run(stores)
}

func serve(ctx context.Context, stores deps.Stores, logger *slog.Logger) error {
	snapshots, err := config.PositiveInt("SNAPSHOT_CONCURRENCY", "16")
	if err != nil {
		return err
	}

	egress, err := config.PositiveInt("EGRESS_BYTES_PER_SECOND", "33554432")
	if err != nil {
		return err
	}

	srv := http.Server{
		Addr: config.Value("HTTP_ADDR", ":8080"),
		Handler: rpctransport.Handler(stores.Catalog, stores.Media, logger, rpctransport.Limits{
			SnapshotConcurrency: snapshots,
			EgressBytesPerSec:   egress, EgressBurstBytes: max(dataset.MaxObjectSize, egress),
		}),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	done := make(chan error, 1)

	go func() {
		logger.Info("catalog listening", "address", srv.Addr)

		done <- srv.ListenAndServe()
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		defer cancel()

		return srv.Shutdown(shutdown)
	}
}
