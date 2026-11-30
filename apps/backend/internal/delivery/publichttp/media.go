package publichttp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/dmamontov/periodic-table/apps/backend/internal/models"
	"github.com/dmamontov/periodic-table/apps/backend/internal/models/dataset"
)

type CatalogReader interface {
	ActiveVersion(context.Context) (string, error)
	PublishedMedia(context.Context, string) (models.MediaObject, error)
	ActiveSpectrumHash(context.Context, string) (string, error)
}

type ObjectReader interface {
	Get(context.Context, string) (io.ReadCloser, error)
}

type handler struct {
	catalog CatalogReader
	objects ObjectReader
	logger  *slog.Logger
}

func Register(mux *http.ServeMux, catalog CatalogReader, objects ObjectReader, logger *slog.Logger) {
	media := &handler{catalog: catalog, objects: objects, logger: logger}
	mux.HandleFunc("GET /media/{hash}", media.getMedia)
	mux.HandleFunc("GET /collection-spectra/{name}", media.legacySpectrum)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	mux.HandleFunc("GET /readyz", media.ready)
}

func (s *handler) getMedia(w http.ResponseWriter, r *http.Request) {
	hash := r.PathValue("hash")
	if !dataset.ValidHash(hash) {
		http.NotFound(w, r)

		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	medium, err := s.catalog.PublishedMedia(ctx, hash)
	if errors.Is(err, models.ErrNotFound) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		s.mediaError(w, err)

		return
	}

	etag := fmt.Sprintf("%q", hash)

	cacheHeaders := func() {
		w.Header().Set("Content-Type", medium.ContentType)
		w.Header().Set("Content-Length", strconv.Itoa(int(medium.Bytes)))
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		w.Header().Set("ETag", etag)
		w.Header().Set("X-Content-Type-Options", "nosniff")

		if medium.ContentType == "application/xml" {
			w.Header().Set("Content-Disposition", "attachment")
		}
	}
	if r.Header.Get("If-None-Match") == etag {
		cacheHeaders()
		w.WriteHeader(http.StatusNotModified)

		return
	}

	if r.Method == http.MethodHead {
		cacheHeaders()

		return
	}

	object, err := s.objects.Get(ctx, hash)
	if err != nil {
		s.mediaError(w, err)

		return
	}
	defer object.Close()

	cacheHeaders()

	if _, err := io.CopyN(w, object, int64(medium.Bytes)); err != nil {
		s.logger.Warn("stream media", "hash", hash, "error", err)
	}
}

func (s *handler) mediaError(w http.ResponseWriter, err error) {
	s.logger.Error("read media", "error", err)
	http.Error(w, "Media temporarily unavailable", http.StatusServiceUnavailable)
}

func (s *handler) legacySpectrum(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if len(name) <= 4 || name[len(name)-4:] != ".xml" || !dataset.ValidID(name[:len(name)-4]) {
		http.NotFound(w, r)

		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	hash, err := s.catalog.ActiveSpectrumHash(ctx, name[:len(name)-4])
	if errors.Is(err, models.ErrNotFound) {
		http.NotFound(w, r)

		return
	}

	if err != nil {
		s.mediaError(w, err)

		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	http.Redirect(w, r, "/media/"+hash, http.StatusTemporaryRedirect) // #nosec G710 -- Relative path with a validated hash.
}

func (s *handler) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if _, err := s.catalog.ActiveVersion(ctx); err != nil {
		http.Error(w, "Catalog unavailable", http.StatusServiceUnavailable)

		return
	}

	w.WriteHeader(http.StatusNoContent)
}
