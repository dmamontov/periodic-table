BEGIN;

SELECT NULLIF(rtrim(pg_read_file('/run/secrets/postgres_reader'), E'\r\n'), '') AS reader_password
\gset

CREATE ROLE catalog_reader LOGIN PASSWORD :'reader_password';
GRANT CONNECT ON DATABASE catalog TO catalog_reader;
GRANT USAGE ON SCHEMA public TO catalog_reader;
ALTER DEFAULT PRIVILEGES FOR ROLE catalog_owner IN SCHEMA public GRANT SELECT ON TABLES TO catalog_reader;

COMMIT;
