#!/bin/sh
set -eu

CATALOG_READER_PASSWORD=$(cat /run/secrets/postgres_reader)
export CATALOG_READER_PASSWORD

psql --set=ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'SQL'
\getenv reader_password CATALOG_READER_PASSWORD
CREATE ROLE catalog_reader LOGIN PASSWORD :'reader_password';
GRANT CONNECT ON DATABASE catalog TO catalog_reader;
GRANT USAGE ON SCHEMA public TO catalog_reader;
ALTER DEFAULT PRIVILEGES FOR ROLE catalog_owner IN SCHEMA public GRANT SELECT ON TABLES TO catalog_reader;
SQL

unset CATALOG_READER_PASSWORD
