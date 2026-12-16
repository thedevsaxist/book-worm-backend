-- Requires PostgreSQL 18+ for uuidv7()

BEGIN;
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    first_name TEXT NOT NULL,
    last_name TEXT NOT NULL,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    hash_password TEXT NOT NULL,
    is_premium BOOLEAN NOT NULL DEFAULT false,
    profile_picture_url TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ
);

COMMENT ON COLUMN users.deleted_at IS 'soft delete, null means active';

CREATE TYPE audio_status AS ENUM ('none', 'processing', 'ready', 'failed');

CREATE TABLE articles (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY ,
    author_id UUID NOT NULL REFERENCES users(id),
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    cover_photo_url TEXT,
    published_at TIMESTAMPTZ,
    audio_status audio_status NOT NULL DEFAULT ('none'),
    audio_url TEXT,
    audio_word_timings JSONB,
    reading_time_seconds INT,
    listening_time_seconds INT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

COMMENT ON COLUMN articles.published_at IS 'NULL means draft';
COMMENT ON COLUMN articles.author_id IS 'no action, users are soft deleted';

CREATE TABLE auth_sessions (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    user_id UUID NOT NULL REFERENCES users(id),
    hash_refresh_token TEXT NOT NULL UNIQUE,
    is_revoked BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL
);

COMMENT ON COLUMN auth_sessions.user_id IS 'revoked in Go transaction on soft delete';
COMMENT ON COLUMN auth_sessions.hash_refresh_token IS 'SHA-256 hashed';

CREATE TYPE last_mode AS ENUM ('reading', 'listening');

CREATE TABLE reading_progress (
    reader_id UUID REFERENCES users(id) ON DELETE CASCADE,
    article_id BIGINT REFERENCES articles(id) ON DELETE CASCADE,
    progress DOUBLE PRECISION NOT NULL DEFAULT 0,
    last_mode last_mode NOT NULL DEFAULT ('reading'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_opened_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (progress >= 0 AND progress <= 1),
    PRIMARY KEY (reader_id, article_id)
);

COMMENT ON COLUMN reading_progress.progress IS 'fraction from 0 to 1; may become a character offset later';

CREATE TABLE topics (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    tag_name TEXT NOT NULL
);

CREATE UNIQUE INDEX ON topics (lower(tag_name));

CREATE TABLE user_topics (
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    topic_id BIGINT REFERENCES topics(id),
    PRIMARY KEY (user_id, topic_id)
);


CREATE TABLE article_topics (
    article_id BIGINT REFERENCES articles(id) ON DELETE CASCADE,
    topic_id BIGINT REFERENCES topics(id),
    PRIMARY KEY (article_id, topic_id)
);


CREATE TABLE follows (
    follower_id UUID REFERENCES users(id) ON DELETE CASCADE,
    following_id UUID REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (following_id <> follower_id),
    PRIMARY KEY (follower_id, following_id)
);
COMMIT;