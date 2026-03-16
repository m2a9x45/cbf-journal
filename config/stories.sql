CREATE TABLE IF NOT EXISTS stories
(
    id         TEXT        PRIMARY KEY,
    user_id    INTEGER     NOT NULL,
    month      TEXT        NOT NULL,
    highlights TEXT[]      NOT NULL,
    entry_ids  INTEGER[]   NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_stories_user
        FOREIGN KEY (user_id)
            REFERENCES users (id)
            ON DELETE CASCADE
);
