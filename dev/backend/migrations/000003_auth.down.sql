-- Ownership and account data cannot be discarded safely by an automatic rollback.
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM users) OR EXISTS (SELECT 1 FROM documents WHERE owner_id IS NOT NULL) THEN
        RAISE EXCEPTION 'Move or back up users and owned documents before reverting auth';
    END IF;
END $$;
ALTER TABLE documents DROP COLUMN owner_id;
DROP TABLE auth_sessions;
DROP TABLE users;
