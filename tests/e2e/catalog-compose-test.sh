#!/bin/sh
set -eu

e2e_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
repo_dir=$(CDPATH= cd -- "$e2e_dir/../.." && pwd)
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
    compose exec -T postgres psql -U catalog_owner -d catalog -v ON_ERROR_STOP=1 \
      -c "UPDATE active_catalog SET version_id = '$initial'" >&2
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
  if [ "$migrated" != '118|354|198|1|0|0|0|0' ]; then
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

restore=true
node "$e2e_dir/catalog-browser-fixture.mjs" "$test_root/spectrum.xml"

sample_answers() {
  printf '%s\n' metal glassVial 'Browser smoke sample' '' '~123' '' 2000-01-02 238 primary /fixture/spectrum.xml y
}

edit_collection() {
  compose run -T --rm --no-deps -v "$test_root:/fixture:ro" "$@" catalog-init collection U --accessible
}

if sample_answers | edit_collection -e S3_ENDPOINT=http://127.0.0.1:1 -e AWS_MAX_ATTEMPTS=1 \
    > "$test_root/collection-error.log" 2>&1; then
  echo 'Collection saved without uploading its spectrum' >&2
  exit 1
fi
if ! grep -q 'upload spectrum' "$test_root/collection-error.log"; then
  cat "$test_root/collection-error.log" >&2
  exit 1
fi
test "$(current)" = "$initial"

sample_answers | edit_collection
collection_version=$(current)
test "$collection_version" != "$initial"

# Keep the other sample fields and its XML when the description is edited.
printf '%s\n' '' '' 'Edited sample' '' '' '' '' '' '' '' y | edit_collection
edited_version=$(current)
test "$edited_version" != "$collection_version"

wishlist_answers() {
  printf '%s\n' '' metal ampoule 'Browser wishlist candidate' 'https://example.test/sample' 2 "$1"
}

wishlist_answers n | compose run -T --rm --no-deps catalog-init wishlist Fe --accessible
test "$(current)" = "$edited_version"

wishlist_answers y | compose run -T --rm --no-deps catalog-init wishlist Fe --accessible
wishlist_version=$(current)
test "$wishlist_version" != "$edited_version"

printf '%s\n' 2 '' '' '' '' '' 3 y | compose run -T --rm --no-deps catalog-init wishlist Fe --accessible
version=$(current)
test "$version" != "$wishlist_version"
compose run -T --rm --no-deps catalog-init migrate up
test "$(current)" = "$version"

spectrum_id=$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc '
  SELECT spectrum_id FROM collection_samples JOIN active_catalog USING (version_id)
  WHERE symbol = $$U$$ AND role = $$current$$
')
test -n "$spectrum_id"
records=$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc '
  SELECT (SELECT count(*) FROM elements WHERE version_id = a.version_id),
         (SELECT count(*) FROM element_translations WHERE version_id = a.version_id),
         (SELECT count(DISTINCT role) FROM collection_samples WHERE version_id = a.version_id),
         (SELECT count(*) FROM wishlist_entries WHERE version_id = a.version_id),
         (SELECT count(*) FROM catalog_media WHERE version_id = a.version_id AND kind = 4)
  FROM active_catalog a
')
test "$records" = '118|354|1|1|1'
test "$(compose exec -T postgres psql -U catalog_owner -d catalog -Atqc '
  SELECT (candidate_data).status FROM wishlist_entries JOIN active_catalog USING (version_id)
  WHERE symbol = $$Fe$$
')" = shipping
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

SPECTRUM_ID="$spectrum_id" node "$e2e_dir/catalog-browser-smoke.mjs"

TEST_CATALOG_VERSION="$version" TEST_SPECTRUM_ID="$spectrum_id" node --input-type=module <<'NODE'
import assert from 'node:assert/strict';
const origin = process.env.SITE_URL ?? 'http://localhost:3003';
const version = Buffer.from(process.env.TEST_CATALOG_VERSION);
const body = Buffer.concat([Buffer.from([0, 0, 0, 0, version.length + 2, 10, version.length]), version]);
const headers = { 'Content-Type': 'application/grpc-web+proto', 'X-Grpc-Web': '1' };
const versionPaths = [
  '/api/catalog/version',
  '/api/catalog.v1.CatalogService/GetCatalogVersion',
  '/catalog.v1.CatalogService/GetCatalogVersion',
];
const snapshotPaths = [
  '/api/catalog/snapshot',
  '/api/catalog.v1.CatalogService/GetCatalogSnapshot',
  '/catalog.v1.CatalogService/GetCatalogSnapshot',
];
async function call(path, body) {
  const response = await fetch(origin + path, { method: 'POST', headers, body });
  assert.equal(response.status, 200, path);
  return Buffer.from(await response.arrayBuffer());
}
for (const [paths, request] of [[versionPaths, Buffer.alloc(5)], [snapshotPaths, body]]) {
  const expected = await call(paths[0], request);
  for (const path of paths.slice(1)) assert.deepEqual(await call(path, request), expected);
}
for (const path of ['/theme-init.js', '/pwa-standalone-init.js', '/favicon.svg']) {
  const resource = await fetch(origin + path);
  assert.equal(resource.status, 200, path);
  await resource.arrayBuffer();
}
for (const path of [versionPaths[0], snapshotPaths[0]]) {
  const invalid = await fetch(origin + path, { method: 'POST', body: '{}', headers: { 'Content-Type': 'application/json' } });
  assert.equal(invalid.status, 415, path);
  await invalid.arrayBuffer();
  const denied = await fetch(origin + path, { headers });
  assert.equal(denied.status, 403, path);
  await denied.arrayBuffer();
}
const responses = await Promise.all(Array.from({ length: 10 }, (_, index) =>
  fetch(origin + snapshotPaths[index % snapshotPaths.length], { method: 'POST', headers, body })));
assert.ok(responses.some((response) => response.ok));
assert.ok(responses.some((response) => response.status === 429 && response.headers.has('Retry-After')));
await Promise.all(responses.map((response) => response.arrayBuffer()));
const unavailableMedia = await fetch(origin + '/media/' + 'f'.repeat(64));
assert.equal(unavailableMedia.status, 404);
const legacyXML = origin + '/collection-spectra/' + process.env.TEST_SPECTRUM_ID + '.xml';
const redirects = await Promise.all(Array.from({ length: 48 }, () => fetch(legacyXML, { redirect: 'manual' })));
assert.ok(redirects.every((response) => response.status === 307), 'legacy XML routes allow a burst of requests');
await Promise.all(redirects.map((response) => response.arrayBuffer()));
const canonical = new URL(redirects[0].headers.get('Location'), origin);
const media = await Promise.all(Array.from({ length: 144 }, () => fetch(canonical, { method: 'HEAD' })));
assert.ok(media.every((response) => response.status === 200), 'published media allows a burst of requests');
console.log('Verified equivalent RPC routes, shared throttling and concurrent delivery of media and XML');
NODE

compose exec -T postgres psql -U catalog_owner -d catalog -v ON_ERROR_STOP=1 \
  -c "UPDATE active_catalog SET version_id = '$initial'"
test "$(current)" = "$initial"
restore=false
echo 'Verified direct collection and wishlist edits, failed spectrum upload, cancellation and offline download'
