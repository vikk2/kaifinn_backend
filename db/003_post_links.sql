-- Link previews: the card a post shows for the first URL in its text.
--
-- A separate table rather than columns on tbl_posts, matching tbl_post_images:
-- most posts carry no link at all, and the metadata is five wide nullable
-- fields that would sit empty on every row.
--
-- The metadata is a SNAPSHOT taken when the post is created, not a live view of
-- the page. A title edited or a page deleted later does not change what the
-- post shows — the same way every other social feed behaves, and the only way
-- the feed can render without fetching a third-party site per card.
--
-- One row per post: post_id is the primary key, so a post has at most one
-- preview even if its text names several URLs.

BEGIN;

CREATE TABLE IF NOT EXISTS tbl_post_links (
    post_id     BIGINT PRIMARY KEY REFERENCES tbl_posts (id),
    -- the URL as resolved after redirects, which is what the card links to
    url         TEXT NOT NULL,
    -- everything below is null when the page could not be read: the card still
    -- renders, as a bare link with its host
    title       TEXT,
    description TEXT,
    image_url   TEXT,
    site_name   TEXT,
    -- BIGINT for the same reason as tbl_articles: the insert passes one
    -- parameter for both user_id and created_by, and Postgres will not deduce
    -- it as bigint and integer at once (42P08)
    created_by  BIGINT,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by  BIGINT,
    updated_at  TIMESTAMP,
    deleted_by  BIGINT,
    deleted_at  TIMESTAMP
);

COMMIT;
