-- The #tags in a post's text, pulled out at write time so they can be queried.
--
-- The tags are already IN tbl_posts.content, so this table stores nothing new —
-- it exists because `content ILIKE '%#otres%'` cannot be indexed, cannot page,
-- and cannot tell #otres from #otresbeach. Extracting once on write turns "posts
-- under a tag" and "which tags are hot" into ordinary indexed queries.
--
-- A table rather than a column, unlike 007's location: a post has MANY tags, so
-- there is nothing to put in a single column. This is the tbl_post_images shape.
--
-- Rows are rewritten wholesale when a post is edited: the text is the source of
-- truth and these rows are derived from it, so reconciling them one by one would
-- be more machinery than deleting and re-inserting a handful of short strings.
--
-- `tag` is stored lowercased by pkg/hashtag.Extract. A tag is an identity rather
-- than a spelling — #Otres and #otres are one topic — and storing both spellings
-- would split a topic's count across two rows and make the trending list argue
-- with itself. The post's own text still renders with the author's own casing.

BEGIN;

CREATE TABLE IF NOT EXISTS tbl_post_hashtags (
    post_id    BIGINT NOT NULL REFERENCES tbl_posts (id),
    tag        TEXT   NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    -- One row per tag per post. A post that says #otres three times is one post
    -- under #otres, not three — without this the trending counts would reward
    -- repetition rather than reach.
    PRIMARY KEY (post_id, tag)
);

-- "posts under this tag, newest first" — the feed query. post_id trails the tag
-- so the index answers the ordering as well as the filter, since post ids climb
-- with time.
CREATE INDEX IF NOT EXISTS idx_post_hashtags_tag
    ON tbl_post_hashtags (tag, post_id DESC);

-- "which tags are hot" walks by post_id to reach only the recent rows, so it
-- needs the reverse order.
CREATE INDEX IF NOT EXISTS idx_post_hashtags_post
    ON tbl_post_hashtags (post_id);

COMMIT;
