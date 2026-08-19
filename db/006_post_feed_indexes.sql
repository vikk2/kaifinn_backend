-- Indexes for keyset pagination of the post feeds.
--
-- The three feeds (/posts, /posts/following, /posts/user/:id) page by asking
-- for rows older than the last one already seen:
--
--     WHERE (p.created_at, p.id) < ($ts, $id)
--     ORDER BY p.created_at DESC, p.id DESC
--     LIMIT $n
--
-- created_at alone is not unique — two posts written in the same millisecond
-- would page unstably — so the id is part of both the comparison and the sort,
-- and therefore of the index.
--
-- Partial on `deleted_at IS NULL` because every one of those queries filters on
-- it and nothing ever pages over deleted posts. That keeps the index to the
-- rows that are actually read.
--
-- Without these, each page is a sequential scan and a sort of the whole table,
-- which is worse than the unpaginated fetch it replaces.

BEGIN;

-- /posts and /posts/following: newest first across all authors. The following
-- feed filters by an EXISTS against tbl_follows rather than by user_id, so it
-- reads the same ordering as the main feed.
CREATE INDEX IF NOT EXISTS idx_posts_created_id
    ON tbl_posts (created_at DESC, id DESC)
    WHERE deleted_at IS NULL;

-- /posts/user/:id: one author's posts, newest first. user_id leads so the
-- index seeks straight to that author and then reads in page order.
CREATE INDEX IF NOT EXISTS idx_posts_user_created_id
    ON tbl_posts (user_id, created_at DESC, id DESC)
    WHERE deleted_at IS NULL;

COMMIT;
