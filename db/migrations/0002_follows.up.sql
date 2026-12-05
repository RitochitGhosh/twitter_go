CREATE TABLE
    follows (
        follower_id BIGINT NOT NULL REFERENCES users (id),
        followee_id BIGINT NOT NULL REFERENCES users (id),
        created_at timestamptz NOT NULL DEFAULT NOW(),
        PRIMARY KEY (follower_id, followee_id), -- This tkes care of whom I follows
        CONSTRAINT no_self_follow CHECK (follower_id <> followee_id)
    );

-- This index answers who follows me
CREATE INDEX follows_followee_id_follower_id_idx ON follows (followee_id, follower_id);
