package rpctransport_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"connectrpc.com/connect"
	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1/catalogv1connect"
	"github.com/dmamontov/periodic-table/apps/backend/internal/delivery/rpctransport"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models"
	"google.golang.org/protobuf/proto"
)

var version = strings.Repeat("a", 64)
var other = strings.Repeat("b", 64)
var errFixtureIO = errors.New("fixture I/O error")

type catalogFixture struct {
	active string
	get    func(string) ([]byte, error)
	media  func(string) (models.MediaObject, error)
	legacy func(string) (string, error)
}

func (f catalogFixture) ActiveVersion(context.Context) (string, error) {
	if f.active == "" {
		return "", models.ErrNotFound
	}

	return f.active, nil
}

func (f catalogFixture) PublishedSnapshot(_ context.Context, hash string) ([]byte, error) {
	return f.get(hash)
}

func (f catalogFixture) PublishedMedia(_ context.Context, hash string) (models.MediaObject, error) {
	return f.media(hash)
}

func (f catalogFixture) ActiveSpectrumHash(_ context.Context, id string) (string, error) {
	return f.legacy(id)
}

type fakeObjects func(string) (io.ReadCloser, error)

func (f fakeObjects) Get(_ context.Context, hash string) (io.ReadCloser, error) { return f(hash) }

var large = rpctransport.Limits{SnapshotConcurrency: 2, EgressBytesPerSec: 1 << 20, EgressBurstBytes: 1 << 20}

func handler(catalog catalogFixture, objects fakeObjects, limits rpctransport.Limits) http.Handler {
	return rpctransport.Handler(catalog, objects, slog.New(slog.NewTextHandler(io.Discard, nil)), limits)
}

func encoded(t *testing.T) []byte {
	t.Helper()

	payload, err := proto.Marshal(&catalogv1.GetCatalogSnapshotResponse{Version: version})
	if err != nil {
		t.Fatal(err)
	}

	return payload
}

func TestGRPCWebCatalog(t *testing.T) {
	payload := encoded(t)

	var reads atomic.Int32

	mux := handler(catalogFixture{active: version, get: func(id string) ([]byte, error) {
		reads.Add(1)

		if id != version {
			return nil, models.ErrNotFound
		}

		return payload, nil
	}}, nil, large)

	server := httptest.NewServer(mux)
	defer server.Close()

	client := catalogv1connect.NewCatalogServiceClient(server.Client(), server.URL+"/api", connect.WithGRPCWeb())
	ctx := t.Context()

	current, err := client.GetCatalogVersion(ctx, connect.NewRequest(&catalogv1.GetCatalogVersionRequest{}))
	if err != nil || current.Msg.Version != version || current.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected version response %v, %v", current, err)
	}

	for range 2 {
		snapshot, err := client.GetCatalogSnapshot(ctx, connect.NewRequest(&catalogv1.GetCatalogSnapshotRequest{Version: version}))
		if err != nil || snapshot.Msg.Version != version || snapshot.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("unexpected snapshot response %v, %v", snapshot, err)
		}
	}

	if reads.Load() != 1 {
		t.Fatalf("expected one DB read, got %d", reads.Load())
	}

	for _, tc := range []struct {
		id   string
		code connect.Code
	}{{"", connect.CodeInvalidArgument}, {other, connect.CodeNotFound}} {
		_, err := client.GetCatalogSnapshot(ctx, connect.NewRequest(&catalogv1.GetCatalogSnapshotRequest{Version: tc.id}))
		if code := connect.CodeOf(err); code != tc.code {
			t.Errorf("expected %v, got %v", tc.code, err)
		}
	}
}

func TestRPCFailures(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  []byte
		err  error
		code connect.Code
	}{
		{"database error", nil, errFixtureIO, connect.CodeInternal},
		{"invalid stored protobuf", []byte{0xff}, nil, connect.CodeInternal},
		{"byte budget", encoded(t), nil, connect.CodeResourceExhausted},
	} {
		t.Run(tc.name, func(t *testing.T) {
			limits := large
			limits.EgressBurstBytes = 1
			mux := handler(catalogFixture{get: func(string) ([]byte, error) { return tc.raw, tc.err }}, nil, limits)

			server := httptest.NewServer(mux)
			defer server.Close()

			client := catalogv1connect.NewCatalogServiceClient(server.Client(), server.URL+"/api", connect.WithGRPCWeb())

			_, err := client.GetCatalogSnapshot(t.Context(), connect.NewRequest(&catalogv1.GetCatalogSnapshotRequest{Version: version}))
			if connect.CodeOf(err) != tc.code {
				t.Fatalf("expected %v, got %v", tc.code, err)
			}

			_, err = client.GetCatalogVersion(t.Context(), connect.NewRequest(&catalogv1.GetCatalogVersionRequest{}))
			if connect.CodeOf(err) != connect.CodeUnavailable {
				t.Fatalf("expected unavailable version, got %v", err)
			}
		})
	}
}

func request(t *testing.T, mux http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()

	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	for name, value := range headers {
		req.Header.Set(name, value)
	}

	mux.ServeHTTP(rec, req)

	return rec
}

func TestStaticMediaIgnoresSnapshotLimits(t *testing.T) {
	limits := rpctransport.Limits{SnapshotConcurrency: 0, EgressBytesPerSec: 1, EgressBurstBytes: 1}
	mux := handler(catalogFixture{
		media: func(string) (models.MediaObject, error) {
			return models.MediaObject{Bytes: 3, ContentType: "application/xml"}, nil
		},
		legacy: func(string) (string, error) { return version, nil },
	}, func(string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("xml")), nil
	}, limits)

	snapshot := request(t, mux, "POST", catalogv1connect.CatalogServiceGetCatalogSnapshotProcedure, nil)
	if snapshot.Code != http.StatusTooManyRequests {
		t.Fatalf("expected a limited catalog snapshot, got %d", snapshot.Code)
	}

	media := request(t, mux, "GET", "/media/"+version, nil)
	if media.Code != http.StatusOK || media.Body.String() != "xml" || media.Header().Get("Retry-After") != "" {
		t.Fatalf("expected an unrestricted media download, got %d %q", media.Code, media.Body.String())
	}

	if got := request(t, mux, "GET", "/collection-spectra/example.xml", nil); got.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected an unrestricted XML redirect, got %d", got.Code)
	}
}

func TestSnapshotConcurrencyLimit(t *testing.T) {
	limits := large
	limits.SnapshotConcurrency = 0
	mux := handler(catalogFixture{}, nil, limits)

	rec := request(t, mux, "POST", catalogv1connect.CatalogServiceGetCatalogSnapshotProcedure, nil)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Fatalf("unexpected response %d %v", rec.Code, rec.Header())
	}
}
