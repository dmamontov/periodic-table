#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
compose() {
  docker compose -f "$repo_dir/deploy/local/docker-compose.yml" "$@"
}
cd "$repo_dir"

test_root=$(mktemp -d)
chmod 755 "$test_root"
initial=''
restore='false'
cleanup() {
  if [ "$restore" = true ]; then
    compose run -T --rm --no-deps catalog-init catalog rollback "$initial" >&2
  fi
  rm -rf "$test_root"
}
trap cleanup EXIT

current() {
  compose exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT version_id FROM active_catalog'
}

if [ "${1:-}" = --fresh ]; then
  compose up -d --wait postgres s3
  compose run -T --rm --no-deps s3-init
  compose build catalog-init
  if compose run -T --rm --no-deps -e S3_ENDPOINT=http://127.0.0.1:1 -e AWS_MAX_ATTEMPTS=1 \
      catalog-init migrate up > "$test_root/migration-error.log" 2>&1; then
    echo 'Migration published a catalog with missing S3 objects' >&2
    exit 1
  fi
  if ! grep -q 'upload' "$test_root/migration-error.log"; then
    cat "$test_root/migration-error.log" >&2
    exit 1
  fi
  migrated=$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc '
    SELECT (SELECT count(*) FROM elements), (SELECT count(*) FROM element_translations),
           (SELECT count(*) FROM catalog_media), (SELECT count(*) FROM catalog_versions),
           (SELECT count(*) FROM active_catalog),
           (SELECT count(*) FROM information_schema.columns WHERE table_schema = $$public$$
            AND data_type IN ($$json$$, $$jsonb$$, $$bytea$$)),
           (SELECT count(*) FROM pg_proc JOIN pg_namespace ON pronamespace = pg_namespace.oid
            WHERE nspname = $$public$$),
           (SELECT count(*) FROM pg_trigger WHERE NOT tgisinternal)
  ')
  if [ "$migrated" != '118|354|210|1|0|0|0|0' ]; then
    printf 'Unexpected initial migration state: %s\n' "$migrated" >&2
    exit 1
  fi
  compose run -T --rm --no-deps catalog-init migrate down
  test "$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT count(*) FROM elements')" = '0'
  compose run -T --rm --no-deps catalog-init migrate down
  test "$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc "SELECT to_regclass('public.elements') IS NULL")" = 't'
  compose run -T --rm --no-deps catalog-init migrate up
  test -n "$(current)"
  compose up -d --build --wait
  echo 'Verified SQL up and down, S3 retry and public catalog activation'
fi

initial=$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc '
  SELECT version_id FROM active_catalog a
  WHERE NOT EXISTS (SELECT FROM collection_samples s WHERE s.version_id = a.version_id)
    AND NOT EXISTS (SELECT FROM wishlist_entries w WHERE w.version_id = a.version_id)
    AND NOT EXISTS (SELECT FROM catalog_media m WHERE m.version_id = a.version_id AND m.kind = 4)
')
test -n "$initial" || { echo 'Run this test on a Compose stack with the public reference catalog active' >&2; exit 1; }

reference_rows=$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc '
  SELECT (SELECT count(*) FROM elements WHERE version_id = a.version_id),
         (SELECT count(*) FROM element_translations WHERE version_id = a.version_id),
         (SELECT count(*) FROM element_isotopes WHERE version_id = a.version_id AND symbol = $sql$Fe$sql$ AND mass = 56),
         (SELECT ((detail_data).properties).density FROM elements
          WHERE version_id = a.version_id AND atomic_number = 26 AND symbol = $sql$Fe$sql$)
  FROM active_catalog a
')
test "$reference_rows" = '118|354|1|7.874'

compose run -T --rm --no-deps catalog-init migrate
test "$(current)" = "$initial"

draft="$test_root/draft"
compose run -T --rm --no-deps --user "$(id -u):$(id -g)" \
  -v "$test_root:/out" catalog-init catalog export "$initial" /out/draft
reference_version=$(compose run -T --rm --no-deps --user "$(id -u):$(id -g)" \
  -v "$test_root:/out:ro" catalog-init catalog validate /out/draft)
test "$reference_version" = "$initial"
node scripts/catalog-browser-fixture.mjs "$draft"

owner_import() {
  compose run -T --rm --no-deps --user "$(id -u):$(id -g)" \
    -v "$draft:/draft:ro" catalog-init catalog "$@" /draft
}

expected=$(owner_import validate)
version=$(owner_import import)
test "$expected" = "$version"
test "$(owner_import import)" = "$version"
test "$(current)" = "$initial"

if compose run -T --rm --no-deps -e S3_BUCKET=missing-test-bucket catalog-init catalog publish "$version" > "$test_root/publish-error.log" 2>&1; then
  echo 'A draft with missing objects was published' >&2
  exit 1
fi
grep -q 'verify' "$test_root/publish-error.log"
test "$(current)" = "$initial"

restore=true
compose run -T --rm --no-deps catalog-init catalog publish "$version"
test "$(current)" = "$version"
compose run -T --rm --no-deps catalog-init migrate up
test "$(current)" = "$version"
records=$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc '
  SELECT (SELECT count(*) FROM elements WHERE version_id = a.version_id),
         (SELECT count(*) FROM element_translations WHERE version_id = a.version_id),
         (SELECT count(DISTINCT role) FROM collection_samples WHERE version_id = a.version_id),
         (SELECT count(*) FROM wishlist_entries WHERE version_id = a.version_id),
         (SELECT count(*) FROM catalog_media WHERE version_id = a.version_id AND kind = 4)
  FROM active_catalog a
')
test "$records" = '118|354|3|1|2'
if [ "${1:-}" = --fresh ]; then
  rejects_update() {
    if compose exec -T postgres psql -U catalog_owner -d catalog -c "$1" > "$test_root/constraint.log" 2>&1; then
      echo "Expected PostgreSQL to reject $2" >&2
      exit 1
    fi
    grep -q "$2" "$test_root/constraint.log"
  }

  rejects_update "UPDATE collection_samples SET position = 1 WHERE role = 'current'" collection_samples_role_position_check
  rejects_update "UPDATE collection_samples SET background_id = 'missing-spectrum'" collection_samples_background_media_fkey
  rejects_update "UPDATE wishlist_entries SET symbol = 'He'" wishlist_entries_wishlist_fkey
fi

compose run -T --rm --no-deps --user "$(id -u):$(id -g)"   -v "$test_root:/out" catalog-init catalog export "$version" /out/export
export_version=$(compose run -T --rm --no-deps --user "$(id -u):$(id -g)"   -v "$test_root:/out:ro" catalog-init catalog validate /out/export)
test "$export_version" = "$version"

node scripts/catalog-browser-smoke.mjs

TEST_CATALOG_VERSION="$version" node --input-type=module <<'NODE'
import assert from 'node:assert/strict';
const origin = process.env.SITE_URL ?? 'http://localhost:3003';
const rpc = origin + '/api/catalog.v1.CatalogService/GetCatalogSnapshot';
const version = Buffer.from(process.env.TEST_CATALOG_VERSION);
const body = Buffer.concat([Buffer.from([0, 0, 0, 0, version.length + 2, 10, version.length]), version]);
const headers = { 'Content-Type': 'application/grpc-web+proto', 'X-Grpc-Web': '1' };
const legacy = await fetch(origin + '/catalog.v1.CatalogService/GetCatalogVersion', {
  method: 'POST', headers, body: Buffer.alloc(5),
});
assert.equal(legacy.status, 200);
await legacy.arrayBuffer();
for (const path of ['/theme-init.js', '/pwa-standalone-init.js', '/favicon.svg']) {
  const resource = await fetch(origin + path);
  assert.equal(resource.status, 200, path);
  await resource.arrayBuffer();
}
const invalid = await fetch(rpc, { method: 'POST', body: '{}', headers: { 'Content-Type': 'application/json' } });
assert.equal(invalid.status, 415);
const responses = await Promise.all(Array.from({ length: 10 }, () => fetch(rpc, { method: 'POST', headers, body })));
assert.ok(responses.some((response) => response.ok));
assert.ok(responses.some((response) => response.status === 429 && response.headers.has('Retry-After')));
await Promise.all(responses.map((response) => response.arrayBuffer()));
const unavailableMedia = await fetch(origin + '/media/' + 'f'.repeat(64));
assert.equal(unavailableMedia.status, 404);
const legacyXML = origin + '/collection-spectra/browser-test-spectrum.xml';
const redirects = await Promise.all(Array.from({ length: 48 }, () => fetch(legacyXML, { redirect: 'manual' })));
assert.ok(redirects.every((response) => response.status === 307), 'legacy XML routes allow a burst of requests');
await Promise.all(redirects.map((response) => response.arrayBuffer()));
const canonical = new URL(redirects[0].headers.get('Location'), origin);
const media = await Promise.all(Array.from({ length: 144 }, () => fetch(canonical, { method: 'HEAD' })));
assert.ok(media.every((response) => response.status === 200), 'published media allows a burst of requests');
console.log('Verified RPC throttling and concurrent delivery of media and legacy XML links');
NODE

compose run -T --rm --no-deps catalog-init catalog rollback "$initial"
test "$(current)" = "$initial"
restore=false
echo 'Verified validation, repeat import, publication failure, offline download, export and rollback'
