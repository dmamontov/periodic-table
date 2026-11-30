//go:build catalog_integration

package integration_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	catalogv1 "github.com/dmamontov/periodic-table/apps/backend/gen/catalog/v1"
	"google.golang.org/protobuf/proto"
)

const grpcContentType = "application/grpc-web+proto"

type proxyClient struct {
	client *http.Client
	origin string
}

type proxyResponse struct {
	status int
	header http.Header
	body   []byte
}

func testCatalogProxy(t *testing.T, origin, version, spectrum string) {
	t.Helper()

	proxy := proxyClient{
		origin: origin,
		client: &http.Client{
			Timeout: 15 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
	t.Cleanup(proxy.client.CloseIdleConnections)

	const (
		versionPath  = "/api/catalog/version"
		snapshotPath = "/api/catalog/snapshot"
	)

	versionRoutes := []string{
		versionPath,
		"/api/catalog.v1.CatalogService/GetCatalogVersion",
		"/catalog.v1.CatalogService/GetCatalogVersion",
	}
	snapshotRoutes := []string{
		snapshotPath,
		"/api/catalog.v1.CatalogService/GetCatalogSnapshot",
		"/catalog.v1.CatalogService/GetCatalogSnapshot",
	}
	versionBody := grpcFrame(t, &catalogv1.GetCatalogVersionRequest{})
	snapshotBody := grpcFrame(t, &catalogv1.GetCatalogSnapshotRequest{Version: version})

	t.Run("short and legacy RPC routes return the same frames", func(t *testing.T) {
		proxy.requireEquivalentRPC(t, versionRoutes, versionBody)
		proxy.requireEquivalentRPC(t, snapshotRoutes, snapshotBody)
	})
	t.Run("static files and unsupported API requests", func(t *testing.T) {
		for _, path := range []string{"/theme-init.js", "/pwa-standalone-init.js", "/favicon.svg"} {
			proxy.requireStatus(t, http.StatusOK, http.MethodGet, path, "", nil)
		}

		for _, path := range []string{versionPath, snapshotPath} {
			proxy.requireStatus(t, http.StatusUnsupportedMediaType, http.MethodPost, path, "application/json", []byte("{}"))
			proxy.requireStatus(t, http.StatusForbidden, http.MethodGet, path, grpcContentType, nil)
		}

		proxy.requireStatus(t, http.StatusNotFound, http.MethodGet, "/api/unknown", "", nil)
	})
	t.Run("snapshot aliases share limits and media stays available", func(t *testing.T) {
		statuses := proxy.burst(t, 10, http.MethodPost, snapshotRoutes, grpcContentType, snapshotBody)

		var accepted, limited bool

		for _, response := range statuses {
			switch response.status {
			case http.StatusOK:
				accepted = true
			case http.StatusTooManyRequests:
				limited = response.header.Get("Retry-After") != ""
				if !limited {
					t.Fatal("snapshot rate limit response has no Retry-After header")
				}
			default:
				t.Fatalf("snapshot request returned HTTP %d", response.status)
			}
		}

		if !accepted || !limited {
			t.Fatalf("snapshot burst: accepted=%t, rate limited=%t; want both", accepted, limited)
		}

		proxy.requireStatus(t, http.StatusNotFound, http.MethodGet, "/media/"+strings.Repeat("f", 64), "", nil)

		legacy := "/collection-spectra/" + url.PathEscape(spectrum) + ".xml"
		redirects := proxy.burst(t, 48, http.MethodGet, []string{legacy}, "", nil)

		canonical := redirects[0].header.Get("Location")
		if !strings.HasPrefix(canonical, "/media/") {
			t.Fatalf("legacy spectrum redirect points to %q", canonical)
		}

		for _, response := range redirects {
			if response.status != http.StatusTemporaryRedirect || response.header.Get("Location") != canonical {
				t.Fatalf("legacy spectrum returned HTTP %d with Location %q", response.status, response.header.Get("Location"))
			}
		}

		for _, response := range proxy.burst(t, 144, http.MethodHead, []string{canonical}, "", nil) {
			if response.status != http.StatusOK {
				t.Fatalf("media burst returned HTTP %d", response.status)
			}
		}
	})
}

func grpcFrame(t *testing.T, message proto.Message) []byte {
	t.Helper()

	data, err := proto.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}

	size := int64(len(data))
	if size > math.MaxUint32 {
		t.Fatal("RPC payload does not fit a gRPC frame")
	}

	//nolint:gosec // len is non-negative and the size check enforces the frame limit.
	return append(binary.BigEndian.AppendUint32([]byte{0}, uint32(size)), data...)
}

func (proxy proxyClient) requireEquivalentRPC(t *testing.T, paths []string, body []byte) {
	t.Helper()

	canonical := proxy.requireStatus(t, http.StatusOK, http.MethodPost, paths[0], grpcContentType, body)
	if !strings.Contains(canonical.header.Get("Content-Type"), "application/grpc-web") {
		t.Fatalf("%s did not return gRPC-Web", paths[0])
	}

	for _, path := range paths[1:] {
		alias := proxy.requireStatus(t, http.StatusOK, http.MethodPost, path, grpcContentType, body)
		if !bytes.Equal(canonical.body, alias.body) {
			t.Fatalf("%s returned different gRPC-Web frames than %s", path, paths[0])
		}
	}
}

func (proxy proxyClient) requireStatus(t *testing.T, status int, method, path, contentType string, body []byte) proxyResponse {
	t.Helper()

	response, err := proxy.request(t.Context(), method, path, contentType, body)
	if err != nil {
		t.Fatal(err)
	}

	if response.status != status {
		t.Fatalf("%s %s returned HTTP %d, want %d", method, path, response.status, status)
	}

	return response
}

func (proxy proxyClient) burst(t *testing.T, count int, method string, paths []string, contentType string, body []byte) []proxyResponse {
	t.Helper()

	type result struct {
		response proxyResponse
		err      error
	}

	results := make(chan result, count)
	ctx := t.Context()

	for i := range count {
		go func(path string) {
			response, err := proxy.request(ctx, method, path, contentType, body)
			results <- result{response: response, err: err}
		}(paths[i%len(paths)])
	}

	responses := make([]proxyResponse, 0, count)
	for range count {
		outcome := <-results
		if outcome.err != nil {
			t.Error(outcome.err)
		}

		responses = append(responses, outcome.response)
	}

	if t.Failed() {
		t.FailNow()
	}

	return responses
}

func (proxy proxyClient) request(ctx context.Context, method, path, contentType string, body []byte) (proxyResponse, error) {
	req, err := http.NewRequestWithContext(ctx, method, proxy.origin+path, bytes.NewReader(body))
	if err != nil {
		return proxyResponse{}, err
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	if contentType == grpcContentType {
		req.Header.Set("X-Grpc-Web", "1")
	}

	response, err := proxy.client.Do(req)
	if err != nil {
		return proxyResponse{}, err
	}
	defer response.Body.Close()

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return proxyResponse{}, fmt.Errorf("read %s %s: %w", method, path, err)
	}

	return proxyResponse{status: response.StatusCode, header: response.Header, body: data}, nil
}
