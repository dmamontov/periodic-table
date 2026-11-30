//go:build catalog_integration

package integration_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type composeStack struct {
	file    string
	project string
	port    string
}

func TestCatalogCompose(t *testing.T) {
	file, err := filepath.Abs("../../../../deploy/local/docker-compose.yml")
	if err != nil {
		t.Fatal(err)
	}

	port := os.Getenv("TEST_WEB_PORT")
	if port == "" {
		port = "13004"
	}

	stack := composeStack{
		file:    file,
		project: fmt.Sprintf("periodic-catalog-test-%d", time.Now().UnixNano()),
		port:    port,
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()

		if t.Failed() {
			logs, logsErr := stack.run(ctx, "", "logs", "--no-color", "--tail", "100")
			if logsErr != nil {
				t.Log(logsErr)
			} else {
				t.Log(logs)
			}
		}

		if _, downErr := stack.run(ctx, "", "down", "--volumes", "--rmi", "local"); downErr != nil {
			t.Error(downErr)
		}
	})

	if !t.Run("migrate and activate the public catalog", stack.testMigrations) {
		return
	}

	var version, spectrum string

	if !t.Run("edit the collection and wishlist", func(t *testing.T) {
		version, spectrum = stack.testOwnerCommands(t)
	}) {
		return
	}

	t.Run("serve catalog and media through nginx", func(t *testing.T) {
		stack.require(t, "", "up", "-d", "--build", "--wait")
		testCatalogProxy(t, "http://127.0.0.1:"+port, version, spectrum)
	})
}

func (stack composeStack) run(ctx context.Context, input string, args ...string) (string, error) {
	command := []string{"compose", "-f", stack.file, "--project-name", stack.project}
	//nolint:gosec // The test passes its own Compose arguments directly, without invoking a shell.
	cmd := exec.CommandContext(ctx, "docker", append(command, args...)...)
	cmd.Env = append(os.Environ(), "WEB_PORT="+stack.port)
	cmd.Stdin = strings.NewReader(input)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("docker compose %s: %w\n%s", strings.Join(args, " "), err, output)
	}

	return strings.TrimSpace(string(output)), nil
}

func (stack composeStack) require(t *testing.T, input string, args ...string) string {
	t.Helper()

	output, err := stack.run(t.Context(), input, args...)
	if err != nil {
		t.Fatal(err)
	}

	return output
}

func (stack composeStack) requireFailure(t *testing.T, message, input string, args ...string) {
	t.Helper()

	_, err := stack.run(t.Context(), input, args...)
	if err == nil || !strings.Contains(err.Error(), message) {
		t.Fatalf("docker compose %s: expected error containing %q, got %v", args[0], message, err)
	}
}

func (stack composeStack) query(t *testing.T, sql string) string {
	t.Helper()

	return stack.require(t, "", "exec", "-T", "postgres", "psql", "-U", "catalog_owner", "-d", "catalog", "-Atqc", sql)
}

func (stack composeStack) migrate(t *testing.T, args ...string) {
	t.Helper()

	command := []string{"run", "-T", "--rm", "--no-deps", "catalog-init", "migrate"}
	stack.require(t, "", append(command, args...)...)
}

func (stack composeStack) activeVersion(t *testing.T) string {
	t.Helper()

	version := stack.query(t, "SELECT version_id FROM active_catalog")
	if version == "" {
		t.Fatal("no active catalog")
	}

	return version
}

func requireValue(t *testing.T, label, actual, expected string) {
	t.Helper()

	if actual != expected {
		t.Fatalf("%s: got %q, want %q", label, actual, expected)
	}
}
