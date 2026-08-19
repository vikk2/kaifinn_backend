-- One-off: collapse notifications written before pkg/notify learned to.
--
-- Likes, follows and shares are toggles, so un-following and following again
-- used to insert a second row rather than moving the first one back to the top.
-- pkg/notify.Create now bumps instead (see its `collapse` argument); this
-- tidies what was written before that.
--
-- Comments and replies (types 2 and 5) are deliberately untouched: each one is
-- a different thing said, so two of them are not a duplicate.
--
-- Soft-deleted rather than removed. Nothing reads a deleted row, and being
-- wrong about what counts as a duplicate should be reversible.

BEGIN;

WITH ranked AS (
    SELECT
        id,
        ROW_NUMBER() OVER (
            PARTITION BY user_id, notification_type_id, actor_id, post_id
            -- the newest survives: it is the one whose timestamp is true
            ORDER BY created_at DESC, id DESC
        ) AS position
    FROM tbl_notifications
    WHERE deleted_at IS NULL
      AND notification_type_id IN (1, 3, 4)
)
UPDATE tbl_notifications n
SET deleted_at = CURRENT_TIMESTAMP
FROM ranked r
WHERE n.id = r.id AND r.position > 1;

COMMIT;
