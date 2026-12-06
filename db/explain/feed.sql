-- The feed query, for one user: make explain U=42
EXPLAIN (
    ANALYZE,
    costs OFF,
    timing OFF
)
SELECT
    p.id,
    u.handle,
    p.body,
    p.created_at
FROM
    follows f
    CROSS JOIN LATERAL (
        SELECT
            id,
            user_id,
            body,
            created_at
        FROM
            posts
        WHERE
            user_id = f.followee_id
            AND id < 9223372026854775807
        ORDER BY
            id DESC
        LIMIT
            21
    ) p
    JOIN users u ON u.id = p.user_id
WHERE
    f.follower_id =:user
    AND p.id < 9223372026854775807
ORDER BY
    p.id DESC
LIMIT
    21;
