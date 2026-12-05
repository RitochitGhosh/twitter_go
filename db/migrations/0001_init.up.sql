CREATE TABLE
    users (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        handle TEXT NOT NULL UNIQUE,
        token_hash bytea NOT NULL UNIQUE,
        created_at timestamptz NOT NULL DEFAULT NOW()
    );

CREATE TABLE
    posts (
        id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
        user_id BIGINT NOT NULL REFERENCES users (id),
        body TEXT NOT NULL CHECK (CHAR_LENGTH(body) BETWEEN 1 AND 280),
        created_at timestamptz NOT NULL DEFAULT NOW()
    );

CREATE INDEX posts_user_id_id_idx ON posts (user_id, id DESC);
