package mediarepo_test

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	mediarepo "github.com/dmamontov/periodic-table/apps/backend/internal/repository/media-repo"
)

func fakeAWS(t *testing.T) {
	t.Helper()
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	// Limit the server failures below to a single request.
	t.Setenv("AWS_MAX_ATTEMPTS", "1")
}

func TestObjectStorageLifecycle(t *testing.T) {
	fakeAWS(t)

	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("GIF89a")))
	medium := &catalogv1.Media{Sha256: hash, Size: 6, ContentType: "image/gif"}

	var stored bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Path; got != "/catalog/catalog/"+hash {
			t.Errorf("unexpected S3 path %s", got)
			w.WriteHeader(http.StatusNotFound)

			return
		}

		switch r.Method {
		case http.MethodPut:
			if r.Header.Get("If-None-Match") != "*" || r.Header.Get("x-amz-meta-sha256") != hash {
				t.Error("write should protect immutable keys and store a checksum")
			}

			raw, err := io.ReadAll(r.Body)
			if string(raw) != "GIF89a" || err != nil {
				t.Errorf("unexpected upload body %q, %v", raw, err)
			}

			if stored {
				w.WriteHeader(http.StatusPreconditionFailed)
				_, _ = io.WriteString(w, "<Error><Code>PreconditionFailed</Code></Error>")

				return
			}

			stored = true

			w.WriteHeader(http.StatusOK)
		case http.MethodHead, http.MethodGet:
			if !stored {
				w.WriteHeader(http.StatusNotFound)

				return
			}

			w.Header().Set("Content-Length", "6")
			w.Header().Set("Content-Type", "image/gif")
			w.Header().Set("x-amz-meta-sha256", hash)

			if r.Method == http.MethodGet {
				_, _ = io.WriteString(w, "GIF89a")
			}
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	ctx := t.Context()

	objects, err := mediarepo.New(ctx, "us-east-1", "catalog", server.URL, true)
	if err != nil {
		t.Fatal(err)
	}

	if err := objects.Verify(ctx, medium); err == nil {
		t.Fatal("accepted missing object")
	}

	if _, err := objects.Get(ctx, hash); err == nil {
		t.Fatal("accepted missing download")
	}

	for range 2 {
		if err := objects.Put(ctx, medium, []byte("GIF89a")); err != nil {
			t.Fatal(err)
		}
	}

	if err := objects.Verify(ctx, medium); err != nil {
		t.Fatal(err)
	}

	if err := objects.VerifyContent(ctx, medium); err != nil {
		t.Fatal(err)
	}

	medium.Size++
	if err := objects.Verify(ctx, medium); err == nil {
		t.Fatal("accepted wrong metadata")
	}

	body, err := objects.Get(ctx, hash)
	if err != nil {
		t.Fatal(err)
	}
	defer body.Close()

	raw, err := io.ReadAll(body)
	if string(raw) != "GIF89a" || err != nil {
		t.Fatalf("expected original bytes, got %q, %v", raw, err)
	}
}

func TestVerifyContentRejectsCorruptionWithValidMetadata(t *testing.T) {
	fakeAWS(t)

	hash := fmt.Sprintf("%x", sha256.Sum256([]byte("GIF89a")))
	medium := &catalogv1.Media{Sha256: hash, Size: 6, ContentType: "image/gif"}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "6")
		w.Header().Set("Content-Type", "image/gif")
		w.Header().Set("x-amz-meta-sha256", hash)
		_, _ = io.WriteString(w, "GIF87a")
	}))
	defer server.Close()

	objects, err := mediarepo.New(t.Context(), "us-east-1", "catalog", server.URL, true)
	if err != nil {
		t.Fatal(err)
	}

	if err := objects.VerifyContent(t.Context(), medium); err == nil || !strings.Contains(err.Error(), "content verification") {
		t.Fatalf("accepted corrupted bytes: %v", err)
	}
}

func TestObjectStoreErrors(t *testing.T) {
	fakeAWS(t)

	if _, err := mediarepo.New(t.Context(), "us-east-1", "", "", false); err == nil {
		t.Fatal("accepted missing bucket")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, "<Error><Code>AccessDenied</Code></Error>")
	}))
	defer server.Close()

	objects, err := mediarepo.New(t.Context(), "us-east-1", "catalog", server.URL, true)
	if err != nil {
		t.Fatal(err)
	}

	if err := objects.Put(t.Context(), &catalogv1.Media{}, []byte("fixture")); err == nil {
		t.Fatal("accepted forbidden upload")
	}
}
