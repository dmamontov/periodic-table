CREATE ROLE catalog_reader LOGIN PASSWORD 'local-catalog-reader';
GRANT CONNECT ON DATABASE catalog TO catalog_reader;
GRANT USAGE ON SCHEMA public TO catalog_reader;
ALTER DEFAULT PRIVILEGES FOR ROLE catalog_owner IN SCHEMA public GRANT SELECT ON TABLES TO catalog_reader;
