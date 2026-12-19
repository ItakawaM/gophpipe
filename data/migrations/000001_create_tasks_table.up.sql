CREATE TABLE IF NOT EXISTS tasks (
    -- checks should be enforced in code as well
    -- those are just defense in-depth

     uuid BLOB PRIMARY KEY NOT NULL CHECK ( length(uuid) = 16 ),
     s3_path TEXT NOT NULL CHECK ( length(s3_path) > 0),
     status INTEGER NOT NULL CHECK ( status IN (0, 1, 2) ), -- 0 = created, 1 = done, 2 = failed
     attempts INTEGER NOT NULL DEFAULT 0 CHECK ( attempts >= 0 ),
     visible_at INTEGER NOT NULL CHECK ( visible_at > 0 ),
     failed_at INTEGER,
     last_error TEXT,

    CHECK ( (status IN (0, 1) AND failed_at IS NULL) OR ( status = 2 AND failed_at IS NOT NULL ) )
) STRICT;

CREATE INDEX IF NOT EXISTS idx_retryable_tasks ON tasks(visible_at) WHERE status = 0;