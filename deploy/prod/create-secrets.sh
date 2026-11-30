#!/bin/sh
set -eu

if [ "$#" -ne 1 ]; then
  echo 'Usage: sh deploy/prod/create-secrets.sh NEW_DIRECTORY' >&2
  exit 2
fi
umask 077
writer_key=$(openssl rand -hex 10)
writer_secret=$(openssl rand -hex 32)
reader_key=$(openssl rand -hex 10)
reader_secret=$(openssl rand -hex 32)
owner_password=$(openssl rand -hex 32)
reader_password=$(openssl rand -hex 32)

mkdir -- "$1"
printf '%s\n' "$owner_password" > "$1/postgres-owner"
printf '%s\n' "$reader_password" > "$1/postgres-reader"
printf '[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n' \
  "$writer_key" "$writer_secret" > "$1/s3-writer.aws"
printf '[default]\naws_access_key_id = %s\naws_secret_access_key = %s\n' \
  "$reader_key" "$reader_secret" > "$1/s3-reader.aws"
cat > "$1/seaweedfs.json" <<JSON
{
  "identities": [
    {
      "name": "catalog-writer",
      "credentials": [{"accessKey": "$writer_key", "secretKey": "$writer_secret"}],
      "actions": ["Read:catalog", "Write:catalog"]
    },
    {
      "name": "catalog-reader",
      "credentials": [{"accessKey": "$reader_key", "secretKey": "$reader_secret"}],
      "actions": ["Read:catalog"]
    }
  ]
}
JSON
# Compose bind-mounts each file into its service. The 0700 parent protects them on the host.
chmod 0644 "$1/postgres-owner" "$1/postgres-reader" "$1/s3-writer.aws" "$1/s3-reader.aws" "$1/seaweedfs.json"
