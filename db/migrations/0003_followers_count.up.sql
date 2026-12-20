ALTER TABLE users
ADD COLUMN followers_count INTEGER NOT NULL DEFAULT 0;

-- Users who already have followers get their count from the follows table.
UPDATE users u
SET
    followers_count = COALESCE(c.total_cnt, 0)
FROM
    (
        SELECT
            followee_id,
            COUNT(*) AS total_cnt
        FROM
            follows
        GROUP BY
            followee_id
    ) c
WHERE
    u.id = c.followee_id;
