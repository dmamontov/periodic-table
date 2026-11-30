package publichttp_test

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

	"github.com/dmamontov/periodic-table/apps/backend/internal/delivery/publichttp"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models"
)

var version = strings.Repeat("a", 64)
var other = strings.Repeat("b", 64)
var errFixtureIO = errors.New("fixture I/O error")

type catalogFixture struct {
	active string
	media  func(string) (models.MediaObject, error)
	legacy func(string) (string, error)
}

func (f catalogFixture) ActiveVersion(context.Context) (string, error) {
	if f.active == "" {
		return "", models.ErrNotFound
	}

	return f.active, nil
}

func (f catalogFixture) PublishedMedia(_ context.Context, hash string) (models.MediaObject, error) {
	return f.media(hash)
}

func (f catalogFixture) ActiveSpectrumHash(_ context.Context, id string) (string, error) {
	return f.legacy(id)
}

type fakeObjects func(string) (io.ReadCloser, error)

func (f fakeObjects) Get(_ context.Context, hash string) (io.ReadCloser, error) { return f(hash) }

func handler(catalog catalogFixture, objects fakeObjects) http.Handler {
	mux := http.NewServeMux()
	publichttp.Register(mux, catalog, objects, slog.New(slog.NewTextHandler(io.Discard, nil)))

	return mux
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

func TestPublishedMediaAndHealth(t *testing.T) {
	var reads atomic.Int32

	mux := handler(catalogFixture{
		active: version,
		media: func(hash string) (models.MediaObject, error) {
			if hash == version {
				return models.MediaObject{Sha256: hash, Bytes: 3, ContentType: "application/xml"}, nil
			}

			return models.MediaObject{}, models.ErrNotFound
		},
		legacy: func(id string) (string, error) {
			if id == "example" {
				return version, nil
			}

			return "", models.ErrNotFound
		},
	}, func(string) (io.ReadCloser, error) {
		reads.Add(1)

		return io.NopCloser(strings.NewReader("xml")), nil
	})

	mediaPath := "/media/" + version

	etag := "\"" + version + "\""
	for _, tc := range []struct {
		method  string
		path    string
		headers map[string]string
		status  int
	}{
		{"GET", "/healthz", nil, http.StatusNoContent},
		{"GET", "/readyz", nil, http.StatusNoContent},
		{"GET", "/media/invalid", nil, http.StatusNotFound},
		{"GET", "/media/" + other, nil, http.StatusNotFound},
		{"POST", mediaPath, nil, http.StatusMethodNotAllowed},
		{"GET", mediaPath, map[string]string{"If-None-Match": etag}, http.StatusNotModified},
		{"HEAD", mediaPath, nil, http.StatusOK},
		{"GET", "/collection-spectra/example.json", nil, http.StatusNotFound},
		{"GET", "/collection-spectra/MALFORMED.xml", nil, http.StatusNotFound},
		{"GET", "/collection-spectra/missing.xml", nil, http.StatusNotFound},
	} {
		if got := request(t, mux, tc.method, tc.path, tc.headers); got.Code != tc.status {
			t.Errorf("%s %s: expected %d, got %d", tc.method, tc.path, tc.status, got.Code)
		}
	}

	if reads.Load() != 0 {
		t.Fatal("conditional, HEAD and unknown requests should not download from S3")
	}

	redirect := request(t, mux, "GET", "/collection-spectra/example.xml", nil)
	if redirect.Code != http.StatusTemporaryRedirect || redirect.Header().Get("Location") != mediaPath {
		t.Fatal("legacy XML URL did not redirect to the canonical object")
	}

	media := request(t, mux, "GET", mediaPath, nil)
	if media.Body.String() != "xml" || media.Header().Get("Content-Type") != "application/xml" ||
		!strings.Contains(media.Header().Get("Cache-Control"), "immutable") || media.Header().Get("Content-Disposition") != "attachment" {
		t.Fatal("media content or cache headers changed")
	}
}

func TestMediaFailures(t *testing.T) {
	for _, tc := range []struct {
		name     string
		storeErr error
		s3Err    error
	}{
		{"database", errFixtureIO, nil},
		{"S3", nil, errFixtureIO},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mux := handler(catalogFixture{
				media:  func(string) (models.MediaObject, error) { return models.MediaObject{Bytes: 2}, tc.storeErr },
				legacy: func(string) (string, error) { return "", errFixtureIO },
			}, func(string) (io.ReadCloser, error) { return nil, tc.s3Err })
			if request(t, mux, "GET", "/media/"+version, nil).Code != http.StatusServiceUnavailable ||
				request(t, mux, "GET", "/readyz", nil).Code != http.StatusServiceUnavailable ||
				request(t, mux, "GET", "/collection-spectra/example.xml", nil).Code != http.StatusServiceUnavailable {
				t.Fatal("database or S3 errors should produce service unavailable")
			}
		})
	}
}
