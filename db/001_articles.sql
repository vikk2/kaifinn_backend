-- Articles: the schema behind /api/v1/{web,mobile}/articles.
--
-- The existing likes/ and comments/ modules are hard-bound to post_id
-- (tbl_likes.post_id, tbl_comments.post_id, both NOT NULL with a FK to
-- tbl_posts), so articles carry their own pair rather than widening those
-- tables into a polymorphic shape. Column layout mirrors tbl_comments and
-- tbl_likes so the queries read the same across features.
--
-- Like counts are NOT denormalised here: posts compute theirs with a COUNT
-- aggregate join (see internal/web/posts/repository.go), and articles follow
-- that. view_count IS a column, because it is written on read rather than
-- derived from anything.

BEGIN;

CREATE TABLE IF NOT EXISTS tbl_articles (
    id            BIGSERIAL PRIMARY KEY,
    title         VARCHAR(200) NOT NULL,
    content       TEXT         NOT NULL,
    thumbnail_url TEXT,
    author_id     BIGINT       NOT NULL REFERENCES tbl_users (id),
    view_count    INTEGER   DEFAULT 0,
    status_id     SMALLINT  DEFAULT 1,
    "order"       INTEGER,
    -- BIGINT, not the INTEGER the older tbl_likes/tbl_comments use: the insert
    -- passes the same $1 for user_id and created_by, and Postgres refuses to
    -- deduce one parameter as both bigint and integer (42P08)
    created_by    BIGINT,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by    BIGINT,
    updated_at    TIMESTAMP,
    deleted_by    BIGINT,
    deleted_at    TIMESTAMP
);

-- the list is ordered newest-first and always filters the soft-deleted out
CREATE INDEX IF NOT EXISTS idx_articles_created_at
    ON tbl_articles (created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_articles_author
    ON tbl_articles (author_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS tbl_article_likes (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES tbl_users (id),
    article_id BIGINT NOT NULL REFERENCES tbl_articles (id),
    status_id  SMALLINT  DEFAULT 1,
    "order"    INTEGER,
    created_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT,
    updated_at TIMESTAMP,
    deleted_by BIGINT,
    deleted_at TIMESTAMP,
    -- unliking is a soft delete, so the pair has to stay unique across both
    -- states for the ON CONFLICT re-like to land on the same row
    UNIQUE (user_id, article_id)
);

CREATE INDEX IF NOT EXISTS idx_article_likes_article
    ON tbl_article_likes (article_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS tbl_article_comments (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES tbl_users (id),
    article_id BIGINT NOT NULL REFERENCES tbl_articles (id),
    content    TEXT   NOT NULL,
    -- NULL for a top-level comment, as in tbl_comments
    parent_id  BIGINT REFERENCES tbl_article_comments (id),
    status_id  SMALLINT  DEFAULT 1,
    "order"    INTEGER,
    created_by BIGINT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by BIGINT,
    updated_at TIMESTAMP,
    deleted_by BIGINT,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_article_comments_article
    ON tbl_article_comments (article_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_article_comments_parent
    ON tbl_article_comments (parent_id);

COMMIT;
