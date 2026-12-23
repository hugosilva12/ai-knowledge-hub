BEGIN;

DELETE FROM schema_migrations WHERE version = 1;
DROP TABLE IF EXISTS documents;

COMMIT;
