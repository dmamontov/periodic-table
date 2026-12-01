#!/bin/sh
set -eu

export MC_CONFIG_DIR=/tmp/mc

mc_retry() {
    attempt=1
    while :; do
        if output=$("$@" 2>&1); then
            printf '%s\n' "$output"
            return 0
        fi
        case "$output" in
            *"connection refused"* | *"Connection refused"* | *"connection reset"*) ;;
            *)
                printf '%s\n' "$output" >&2
                return 1
                ;;
        esac
        if [ "$attempt" -ge 45 ]; then
            printf '%s\n' "$output" >&2
            return 1
        fi
        attempt=$((attempt + 1))
        sleep 2
    done
}

root_password="${MINIO_ROOT_PASSWORD:-}"
if [ -z "$root_password" ] && [ -f /run/secrets/minio_root_password ]; then
    IFS= read -r root_password < /run/secrets/minio_root_password || test -n "$root_password"
fi
test -n "$root_password"

mc_retry mc alias set --api S3v4 storage "$S3_ENDPOINT" "$MINIO_ROOT_USER" "$root_password" >/dev/null
mc_retry mc ping --exit --error-count 45 --interval 2 storage >/dev/null
mc_retry mc ready storage

aws_value() {
    awk -F '=' -v key="$1" '
        $1 ~ ("^[[:space:]]*" key "[[:space:]]*$") {
            sub(/^[^=]*=[[:space:]]*/, "")
            sub(/[[:space:]]*$/, "")
            print
            exit
        }
    ' "$2"
}

reader=/run/secrets/s3_reader
writer=/run/secrets/s3_writer
reader_key=$(aws_value aws_access_key_id "$reader")
writer_key=$(aws_value aws_access_key_id "$writer")
test -n "$reader_key"
test -n "$writer_key"
test "$reader_key" != "$writer_key"
test "$reader_key" != "$MINIO_ROOT_USER"
test "$writer_key" != "$MINIO_ROOT_USER"

mc_retry mc mb --ignore-existing "storage/$S3_BUCKET"

configure_user() {
    role="$1" key="$2" credentials="$3" write_action="$4"
    secret=$(aws_value aws_secret_access_key "$credentials")
    test -n "$secret"

    printf '%s\n' \
        '{"Version":"2012-10-17","Statement":[' \
        '{ "Effect":"Allow","Action":["s3:GetBucketLocation","s3:ListBucket"],"Resource":["arn:aws:s3:::'"$S3_BUCKET"'"] },' \
        '{ "Effect":"Allow","Action":["s3:GetObject"'"$write_action"'],"Resource":["arn:aws:s3:::'"$S3_BUCKET"'/catalog/*"] }' \
        ']}' > "/tmp/$role.json"
    mc_retry mc admin policy create storage "$role" "/tmp/$role.json" >/dev/null
    mc_retry mc admin user add storage "$key" "$secret" >/dev/null
    if ! output=$(mc_retry mc --json admin policy attach storage "$role" --user "$key"); then
        case "$output" in
            *XMinioAdminPolicyChangeAlreadyApplied*) ;;
            *) printf '%s\n' "$output" >&2; exit 1 ;;
        esac
    fi
}

configure_user catalog-reader "$reader_key" "$reader" ''
configure_user catalog-writer "$writer_key" "$writer" ', "s3:PutObject"'
