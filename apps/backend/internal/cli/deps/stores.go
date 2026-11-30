package deps

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/dmamontov/periodic-table/apps/backend/internal/config"
	catalogrepo "github.com/dmamontov/periodic-table/apps/backend/internal/repository/catalog-repo"
	mediarepo "github.com/dmamontov/periodic-table/apps/backend/internal/repository/media-repo"
	"github.com/dmamontov/periodic-table/apps/backend/internal/usecases/catalog"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Stores struct {
	Pool           *pgxpool.Pool
	Catalog        *catalogrepo.Repository
	Media          *mediarepo.Repository
	CatalogUseCase *catalog.UseCase
}

func OpenStores(ctx context.Context) (Stores, error) {
	pool, err := OpenPool(ctx)
	if err != nil {
		return Stores{}, err
	}

	pathStyle, _ := strconv.ParseBool(os.Getenv("S3_PATH_STYLE"))

	objects, err := mediarepo.New(ctx, config.Value("AWS_REGION", "us-east-1"), os.Getenv("S3_BUCKET"), os.Getenv("S3_ENDPOINT"), pathStyle)
	if err != nil {
		pool.Close()

		return Stores{}, err
	}

	repository := catalogrepo.New(pool)

	return Stores{
		Pool:           pool,
		Catalog:        repository,
		Media:          objects,
		CatalogUseCase: catalog.New(repository, objects),
	}, nil
}

func OpenPool(ctx context.Context) (*pgxpool.Pool, error) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return nil, errors.New("DATABASE_URL is required")
	}

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}

	if path := os.Getenv("DATABASE_PASSWORD_FILE"); path != "" {
		password, err := os.ReadFile(path) // #nosec G304 G703 -- The operator supplies the mounted secret path.
		if err != nil {
			return nil, fmt.Errorf("read database password: %w", err)
		}

		config.ConnConfig.Password = strings.TrimRight(string(password), "\r\n")
		if config.ConnConfig.Password == "" {
			return nil, errors.New("database password file is empty")
		}
	}

	return pgxpool.NewWithConfig(ctx, config)
}
