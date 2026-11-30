//go:build catalog_integration

package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func (stack composeStack) testMigrations(t *testing.T) {
	stack.require(t, "", "up", "-d", "--wait", "postgres", "s3")
	stack.require(t, "", "run", "-T", "--rm", "--no-deps", "s3-init")
	stack.require(t, "", "build", "catalog-init")
	stack.requireFailure(t, "upload", "", "run", "-T", "--rm", "--no-deps",
		"-e", "S3_ENDPOINT=http://127.0.0.1:1", "-e", "AWS_MAX_ATTEMPTS=1", "catalog-init", "migrate", "up")

	requireValue(t, "migrated rows and schema after the failed upload", stack.query(t, `
		SELECT (SELECT count(*) FROM elements), (SELECT count(*) FROM element_translations),
		       (SELECT count(*) FROM catalog_media), (SELECT count(*) FROM catalog_versions),
		       (SELECT count(*) FROM active_catalog),
		       (SELECT count(*) FROM information_schema.columns WHERE table_schema = 'public'
		        AND data_type IN ('json', 'jsonb', 'bytea')),
		       (SELECT count(*) FROM pg_proc JOIN pg_namespace ON pronamespace = pg_namespace.oid
		        WHERE nspname = 'public'),
		       (SELECT count(*) FROM pg_trigger WHERE NOT tgisinternal)
	`), "118|354|198|1|0|0|0|0")

	stack.migrate(t, "down")
	requireValue(t, "element count after data rollback", stack.query(t, "SELECT count(*) FROM elements"), "0")
	stack.migrate(t, "down")
	requireValue(t, "elements removed after schema rollback", stack.query(t, "SELECT to_regclass('public.elements') IS NULL"), "t")
	stack.migrate(t, "up")
	initial := stack.activeVersion(t)

	requireValue(t, "public reference rows", stack.query(t, `
		SELECT (SELECT count(*) FROM elements WHERE version_id = a.version_id),
		       (SELECT count(*) FROM element_translations WHERE version_id = a.version_id),
		       (SELECT count(*) FROM element_isotopes WHERE version_id = a.version_id AND symbol = 'Fe' AND mass = 56),
		       (SELECT ((detail_data).properties).density FROM elements
		        WHERE version_id = a.version_id AND atomic_number = 26 AND symbol = 'Fe'),
		       (SELECT count(*) FROM collection_samples WHERE version_id = a.version_id),
		       (SELECT count(*) FROM wishlist_entries WHERE version_id = a.version_id),
		       (SELECT count(*) FROM catalog_media WHERE version_id = a.version_id AND kind = 4)
		FROM active_catalog a
	`), "118|354|1|7.874|0|0|0")

	stack.migrate(t)
	requireValue(t, "active catalog after repeated migration", stack.activeVersion(t), initial)
}

func (stack composeStack) testOwnerCommands(t *testing.T) (string, string) {
	t.Helper()
	initial := stack.activeVersion(t)

	fixture, err := filepath.Abs("../fixtures/spectrum.xml")
	if err != nil {
		t.Fatal(err)
	}

	answers, err := os.ReadFile("../fixtures/collection-answers.txt")
	if err != nil {
		t.Fatal(err)
	}

	collection := []string{"catalog-init", "collection", "U", "--accessible"}
	run := []string{"run", "-T", "--rm", "--no-deps", "-v", fixture + ":/fixture/spectrum.xml:ro"}
	failingUpload := append([]string{}, run...)
	failingUpload = append(failingUpload, "-e", "S3_ENDPOINT=http://127.0.0.1:1", "-e", "AWS_MAX_ATTEMPTS=1")
	stack.requireFailure(t, "upload spectrum", string(answers), append(failingUpload, collection...)...)
	requireValue(t, "active catalog after failed spectrum upload", stack.activeVersion(t), initial)

	stack.require(t, string(answers), append(run, collection...)...)
	published := stack.requireNewVersion(t, initial)

	spectrum := stack.currentSpectrum(t)
	if spectrum == "" {
		t.Fatal("CLI did not attach the spectrum")
	}

	// Accept defaults for the existing fields and change only the description.
	editedSample := strings.Join([]string{"", "", "Edited sample", "", "", "", "", "", "", "", "y", ""}, "\n")
	stack.require(t, editedSample, append(run, collection...)...)
	edited := stack.requireNewVersion(t, published)
	requireValue(t, "spectrum after editing collection", stack.currentSpectrum(t), spectrum)

	wishlist := []string{"run", "-T", "--rm", "--no-deps", "catalog-init", "wishlist", "Fe", "--accessible"}
	candidate := "\nmetal\nampoule\nSynthetic wishlist candidate\nhttps://example.test/sample\n2\n"
	stack.require(t, candidate+"n\n", wishlist...)
	requireValue(t, "active catalog after cancelled wishlist edit", stack.activeVersion(t), edited)
	stack.require(t, candidate+"y\n", wishlist...)
	wishlisted := stack.requireNewVersion(t, edited)
	stack.require(t, "2\n\n\n\n\n\n3\ny\n", wishlist...)
	version := stack.requireNewVersion(t, wishlisted)

	stack.migrate(t, "up")
	requireValue(t, "active catalog after migration with owner data", stack.activeVersion(t), version)
	requireValue(t, "catalog rows after owner edits", stack.query(t, `
		SELECT (SELECT count(*) FROM elements WHERE version_id = a.version_id),
		       (SELECT count(*) FROM element_translations WHERE version_id = a.version_id),
		       (SELECT count(DISTINCT role) FROM collection_samples WHERE version_id = a.version_id),
		       (SELECT count(*) FROM wishlist_entries WHERE version_id = a.version_id),
		       (SELECT count(*) FROM catalog_media WHERE version_id = a.version_id AND kind = 4)
		FROM active_catalog a
	`), "118|354|1|1|1")
	requireValue(t, "updated wishlist status", stack.query(t, `
		SELECT (candidate_data).status FROM wishlist_entries JOIN active_catalog USING (version_id)
		WHERE symbol = 'Fe'
	`), "shipping")

	for _, check := range []struct{ sql, constraint string }{
		{"UPDATE collection_samples SET position = 1 WHERE role = 'current'", "collection_samples_role_position_check"},
		{"UPDATE collection_samples SET background_id = 'missing-spectrum'", "collection_samples_background_media_fkey"},
		{"UPDATE wishlist_entries SET symbol = 'He'", "wishlist_entries_wishlist_fkey"},
	} {
		stack.requireFailure(t, check.constraint, "", "exec", "-T", "postgres", "psql", "-U", "catalog_owner", "-d", "catalog", "-c", check.sql)
	}

	return version, spectrum
}

func (stack composeStack) currentSpectrum(t *testing.T) string {
	t.Helper()

	return stack.query(t, `
		SELECT spectrum_id FROM collection_samples JOIN active_catalog USING (version_id)
		WHERE symbol = 'U' AND role = 'current'
	`)
}

func (stack composeStack) requireNewVersion(t *testing.T, previous string) string {
	t.Helper()

	version := stack.activeVersion(t)
	if version == previous {
		t.Fatalf("CLI did not advance active catalog %q", previous)
	}

	return version
}
