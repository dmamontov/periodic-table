package cli_test

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/dmamontov/periodic-table/apps/backend/internal/cli"
)

func runCommand(ctx context.Context, input io.Reader, output io.Writer, args ...string) error {
	cmd := cli.New(slog.New(slog.NewTextHandler(io.Discard, nil))) //nolint:contextcheck // Cobra receives ctx at ExecuteContext.
	cmd.SetArgs(args)
	cmd.SetIn(input)
	cmd.SetOut(output)

	return cmd.ExecuteContext(ctx)
}

func TestCLIRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"publish hash", []string{"catalog", "publish", "../../draft"}, "invalid catalog version"},
		{"rollback hash", []string{"catalog", "rollback", ""}, "invalid catalog version"},
		{"missing publish args", []string{"catalog", "publish"}, "accepts 1 arg"},
		{"missing database settings", []string{"migrate"}, "DATABASE_URL is required"},
		{"invalid draft", []string{"catalog", "validate", "/path/to/missing-draft"}, "no such file"},
		{"invalid import", []string{"catalog", "import", "/path/to/missing-draft"}, "no such file"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("DATABASE_URL", "")

			err := runCommand(t.Context(), strings.NewReader(""), io.Discard, tc.args...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("wanted %q, got %v", tc.want, err)
			}
		})
	}
}

func TestPositiveRuntimeSettings(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://example:test@127.0.0.1:1/catalog")
	t.Setenv("DATABASE_PASSWORD_FILE", "")
	t.Setenv("S3_BUCKET", "fixture")
	t.Setenv("AWS_ACCESS_KEY_ID", "fixture")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fixture")
	t.Setenv("AWS_EC2_METADATA_DISABLED", "true")
	t.Setenv("HTTP_ADDR", "127.0.0.1:-1")

	for _, tc := range []struct{ snapshots, egress, want string }{
		{"", "", "listen tcp"},
		{"22", "100", "listen tcp"},
		{"-1", "100", "SNAPSHOT_CONCURRENCY must be a positive integer"},
		{"22", "invalid", "EGRESS_BYTES_PER_SECOND must be a positive integer"},
	} {
		t.Setenv("SNAPSHOT_CONCURRENCY", tc.snapshots)
		t.Setenv("EGRESS_BYTES_PER_SECOND", tc.egress)

		err := runCommand(t.Context(), nil, io.Discard, "serve")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("expected %q, got %v", tc.want, err)
		}
	}
}
