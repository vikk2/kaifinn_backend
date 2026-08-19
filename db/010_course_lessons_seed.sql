-- Gives every existing course the six lessons the UI used to invent, so the
-- feature has something to show the moment it ships rather than turning every
-- course page into an empty list.
--
-- The titles and durations are the ones that were hardcoded in
-- pages/courses/[id].vue, and the first two stay free — that is the preview /
-- locked split the page was already drawing, now backed by a row.
--
-- `video_url` is deliberately left NULL. A seed cannot invent a film, and a
-- placeholder URL that 404s would look like a broken player rather than a
-- course awaiting its content. The player says "not available yet" instead.
--
-- Re-runnable: courses that already have lessons are skipped, so this cannot
-- double-seed a course on a second run.

BEGIN;

INSERT INTO tbl_lessons (course_id, title, duration_minutes, is_free, "order")
SELECT c.id, l.title, l.minutes, l.is_free, l.ord
FROM tbl_courses c
CROSS JOIN (VALUES
    ('Introduction',                  7,  true,  0),
    ('Getting set up',                12, true,  1),
    ('Core concepts',                 18, false, 2),
    ('Building your first project',   24, false, 3),
    ('Working with state',            16, false, 4),
    ('Putting it all together',       21, false, 5)
) AS l(title, minutes, is_free, ord)
WHERE c.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM tbl_lessons existing
      WHERE existing.course_id = c.id AND existing.deleted_at IS NULL
  );

COMMIT;
