-- Where a post was posted from: a free-text place name the author typed, shown
-- under their name on the card.
--
-- A COLUMN on tbl_posts rather than its own table, which is the opposite of the
-- call made for link previews in 003 — worth saying why, since that file argues
-- the other way:
--
--   * 003's reasoning was five wide nullable fields sitting empty on most rows.
--     A location is one narrow one, so the cost it saves is not there to save.
--
--   * The feed loop in listPosts already runs two extra queries per post (images
--     and the link preview). A tbl_post_locations would make that a third. As a
--     column it comes back inside feedRowSelect for free, which matters on the
--     one query the whole feed hangs on.
--
-- Free text, deliberately: no place id, no coordinates, no geocoding provider.
-- It is a caption, not a queryable place. That means "Phnom Penh" and
-- "phnom penh" are two different strings to this column, and it cannot answer
-- "posts near me" — both are accepted trade-offs, not oversights. Adding
-- coordinates later means a second migration and no way to backfill the rows
-- written before it.
--
-- NULL rather than '' for a post with no location: a post that never named a
-- place and a post whose place is the empty string are the same thing, and only
-- one of them should be representable.

BEGIN;

ALTER TABLE tbl_posts
    ADD COLUMN IF NOT EXISTS location TEXT;

COMMIT;
