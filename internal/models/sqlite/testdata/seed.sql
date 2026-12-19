-- Development seed data for the tasks table.
--
-- Timestamps are unix seconds relative to now.
-- Running it again resets the seeded tasks to their initial state.
-- Attempts assume a max of 3.

INSERT OR REPLACE INTO tasks (uuid, s3_path, status, attempts, visible_at, failed_at, last_error)
VALUES
    -- ready to claim: created, visible, attempts left
    (X'0193D8A0000070008000000000000001', 'uploads/images/cat.png',       0, 0, unixepoch() - 300, NULL, NULL),
    (X'0193D8A0000070008000000000000002', 'uploads/images/dog.jpg',       0, 0, unixepoch() - 120, NULL, NULL),
    (X'0193D8A0000070008000000000000003', 'uploads/documents/report.pdf', 0, 0, unixepoch() - 60,  NULL, NULL),
    (X'0193D8A0000070008000000000000004', 'uploads/videos/retry.mp4',     0, 1, unixepoch() - 30,  NULL, NULL), -- retry

    -- processing: created, claimed at least once, invisible for an hour
    (X'0193D8A0000070008000000000000011', 'uploads/images/landscape.png', 0, 1, unixepoch() + 3600, NULL, NULL),
    (X'0193D8A0000070008000000000000012', 'uploads/videos/intro.mp4',     0, 2, unixepoch() + 3600, NULL, NULL),
    (X'0193D8A0000070008000000000000013', 'uploads/audio/podcast.mp3',    0, 3, unixepoch() + 3600, NULL, NULL), -- last attempt

    -- failed: final status
    (X'0193D8A0000070008000000000000021', 'uploads/images/corrupted.png', 2, 1, unixepoch() - 7200, unixepoch() - 7190, 'invalid image header'),
    (X'0193D8A0000070008000000000000022', 'uploads/documents/gone.pdf',   2, 2, unixepoch() - 3600, unixepoch() - 3595, 's3 object not found'),
    (X'0193D8A0000070008000000000000023', 'uploads/videos/huge.mp4',      2, 3, unixepoch() - 1800, unixepoch() - 1740, 'retries exceeded');
