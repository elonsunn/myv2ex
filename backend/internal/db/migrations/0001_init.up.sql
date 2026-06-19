-- 0001_init.up.sql
-- The full schema for our V2EX clone MVP.
-- Each table maps to a core concept of the site.

-- ---------------------------------------------------------------------------
-- users: people who can log in, post topics and reply.
-- ---------------------------------------------------------------------------
CREATE TABLE users (
    id            BIGSERIAL    PRIMARY KEY,
    username      VARCHAR(40)  NOT NULL UNIQUE,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    avatar_url    TEXT         NOT NULL DEFAULT '',
    bio           TEXT         NOT NULL DEFAULT '',
    website       TEXT         NOT NULL DEFAULT '',
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- nodes: categories that group topics (e.g. "tech", "jobs", "qna").
-- ---------------------------------------------------------------------------
CREATE TABLE nodes (
    id           BIGSERIAL    PRIMARY KEY,
    name         VARCHAR(60)  NOT NULL UNIQUE,   -- url slug, e.g. "tech"
    title        VARCHAR(120) NOT NULL,          -- display name, e.g. "Tech"
    description  TEXT         NOT NULL DEFAULT '',
    topics_count INTEGER      NOT NULL DEFAULT 0, -- denormalized counter
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------------
-- topics: a post/thread created by a user inside a node.
-- ---------------------------------------------------------------------------
CREATE TABLE topics (
    id              BIGSERIAL    PRIMARY KEY,
    title           VARCHAR(255) NOT NULL,
    content         TEXT         NOT NULL DEFAULT '',
    author_id       BIGINT       NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    node_id         BIGINT       NOT NULL REFERENCES nodes(id) ON DELETE CASCADE,
    replies_count   INTEGER      NOT NULL DEFAULT 0,    -- denormalized counter
    last_replied_at TIMESTAMPTZ,                        -- NULL until first reply
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT now(),
    -- Full-text search index column, kept in sync automatically by Postgres.
    search_vector   tsvector GENERATED ALWAYS AS (
        to_tsvector('simple', title || ' ' || content)
    ) STORED
);

CREATE INDEX idx_topics_node_id          ON topics (node_id);
CREATE INDEX idx_topics_author_id        ON topics (author_id);
-- Order feeds by "most recently active" (reply time, falling back to creation).
CREATE INDEX idx_topics_last_active      ON topics (COALESCE(last_replied_at, created_at) DESC);
CREATE INDEX idx_topics_search_vector    ON topics USING GIN (search_vector);

-- ---------------------------------------------------------------------------
-- replies: comments on a topic.
-- ---------------------------------------------------------------------------
CREATE TABLE replies (
    id         BIGSERIAL   PRIMARY KEY,
    topic_id   BIGINT      NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    author_id  BIGINT      NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    content    TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_replies_topic_id ON replies (topic_id, created_at);

-- ---------------------------------------------------------------------------
-- favorites: a user bookmarking a topic (many-to-many join table).
-- ---------------------------------------------------------------------------
CREATE TABLE favorites (
    user_id    BIGINT      NOT NULL REFERENCES users(id)  ON DELETE CASCADE,
    topic_id   BIGINT      NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, topic_id)
);

-- ---------------------------------------------------------------------------
-- notifications: e.g. "someone replied to your topic".
-- ---------------------------------------------------------------------------
CREATE TABLE notifications (
    id         BIGSERIAL   PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- recipient
    actor_id   BIGINT      NOT NULL REFERENCES users(id) ON DELETE CASCADE, -- who caused it
    type       VARCHAR(40) NOT NULL,                                        -- e.g. "reply"
    topic_id   BIGINT      REFERENCES topics(id)  ON DELETE CASCADE,
    reply_id   BIGINT      REFERENCES replies(id) ON DELETE CASCADE,
    is_read    BOOLEAN     NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_notifications_user ON notifications (user_id, created_at DESC);
