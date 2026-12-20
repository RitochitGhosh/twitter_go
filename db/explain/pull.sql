-- The pull, for one reader: make explain Q=pull U=363
EXPLAIN (
    ANALYZE,
    costs OFF,
    timing OFF
)
SELECT
    p.id
FROM
    follows f
    JOIN users u ON u.id = f.followee_id
    AND u.followers_count >= 1000
    CROSS JOIN LATERAL (
        SELECT
            id
        FROM
            posts
        WHERE
            user_id = f.followee_id
            AND id < 9223372036854775807
        ORDER BY
            id DESC
        LIMIT
            21
    ) p
WHERE
    f.follower_id = :user
ORDER BY
    p.id DESC
LIMIT
    21;
