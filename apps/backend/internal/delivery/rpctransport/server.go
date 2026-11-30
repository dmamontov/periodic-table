package rpctransport

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"connectrpc.com/connect"
	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1/catalogv1connect"
	"github.com/dmamontov/periodic-table/apps/backend/internal/delivery/publichttp"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
	lru "github.com/hashicorp/golang-lru/v2"
	"golang.org/x/time/rate"
	"google.golang.org/protobuf/proto"
)

type Limits struct {
	SnapshotConcurrency int
	EgressBytesPerSec   int
	EgressBurstBytes    int
}

type catalogReader interface {
	publichttp.CatalogReader
	PublishedSnapshot(context.Context, string) ([]byte, error)
}

type service struct {
	catalog catalogReader
	logger  *slog.Logger
	cache   *lru.Cache[string, *cachedSnapshot]
	rpc     chan struct{}
	egress  *rate.Limiter
}

type cachedSnapshot struct {
	message *catalogv1.GetCatalogSnapshotResponse
	size    int
}

func Handler(catalog catalogReader, objects publichttp.ObjectReader, logger *slog.Logger, limits Limits) http.Handler {
	cache, err := lru.New[string, *cachedSnapshot](4)
	if err != nil {
		panic(err)
	}

	service := &service{
		catalog: catalog, logger: logger, cache: cache,
		rpc:    make(chan struct{}, limits.SnapshotConcurrency),
		egress: rate.NewLimiter(rate.Limit(limits.EgressBytesPerSec), limits.EgressBurstBytes),
	}
	mux := http.NewServeMux()
	path, handler := catalogv1connect.NewCatalogServiceHandler(
		service,
		connect.WithReadMaxBytes(4096),
		connect.WithSendMaxBytes(dataset.MaxSnapshotSize),
	)
	rpc := http.NewServeMux()
	rpc.Handle(path, http.MaxBytesHandler(handler, 8192))
	rpc.Handle(catalogv1connect.CatalogServiceGetCatalogSnapshotProcedure,
		http.MaxBytesHandler(service.limitSnapshotConcurrency(handler), 8192))
	mux.Handle("/api/", http.StripPrefix("/api", rpc))
	mux.Handle(path, rpc)
	publichttp.Register(mux, catalog, objects, logger)

	return mux
}

func (s *service) GetCatalogVersion(
	ctx context.Context, _ *connect.Request[catalogv1.GetCatalogVersionRequest],
) (*connect.Response[catalogv1.GetCatalogVersionResponse], error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	id, err := s.catalog.ActiveVersion(ctx)
	if err != nil {
		s.logger.Warn("read active catalog", "error", err)

		return nil, connect.NewError(connect.CodeUnavailable, errors.New("catalog temporarily unavailable"))
	}

	res := connect.NewResponse(&catalogv1.GetCatalogVersionResponse{Version: id})
	res.Header().Set("Cache-Control", "no-store")

	return res, nil
}

func (s *service) GetCatalogSnapshot(
	ctx context.Context, req *connect.Request[catalogv1.GetCatalogSnapshotRequest],
) (*connect.Response[catalogv1.GetCatalogSnapshotResponse], error) {
	if !dataset.ValidHash(req.Msg.Version) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid catalog version"))
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	snapshot, found := s.cache.Get(req.Msg.Version)
	if !found {
		raw, err := s.catalog.PublishedSnapshot(ctx, req.Msg.Version)
		if errors.Is(err, models.ErrNotFound) {
			return nil, connect.NewError(connect.CodeNotFound, errors.New("unknown catalog version"))
		}

		if err != nil {
			return nil, s.rpcError(err)
		}

		message := &catalogv1.GetCatalogSnapshotResponse{}
		if err := proto.Unmarshal(raw, message); err != nil {
			return nil, s.rpcError(err)
		}
		// Precompute protobuf size before sharing the immutable message with handlers.
		proto.Size(message)
		snapshot = &cachedSnapshot{message: message, size: len(raw)}
		s.cache.Add(req.Msg.Version, snapshot)
	}

	if !s.egress.AllowN(time.Now(), snapshot.size) {
		return nil, overBudget()
	}

	response := connect.NewResponse(snapshot.message)
	response.Header().Set("Cache-Control", "no-store")

	return response, nil
}

func (s *service) limitSnapshotConcurrency(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case s.rpc <- struct{}{}:
			defer func() { <-s.rpc }()

			next.ServeHTTP(w, r)
		default:
			tooManyRequests(w)
		}
	})
}

func overBudget() error {
	err := connect.NewError(connect.CodeResourceExhausted, errors.New("catalog download rate exceeded"))
	err.Meta().Set("Retry-After", "2")

	return err
}

func (s *service) rpcError(err error) error {
	s.logger.Error("read catalog snapshot", "error", err)

	return connect.NewError(connect.CodeInternal, errors.New("catalog temporarily unavailable"))
}

func tooManyRequests(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "2")
	w.Header().Set("Cache-Control", "no-store")
	http.Error(w, "Download rate exceeded", http.StatusTooManyRequests)
}
