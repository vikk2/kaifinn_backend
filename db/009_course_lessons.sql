-- The lessons a course is made of — the thing a buyer actually gets.
--
-- Until now the "Course content" list was a hardcoded array in
-- pages/courses/[id].vue, so every course showed the same six invented lessons
-- and enrolling changed nothing you could open.
--
-- ACCESS
--
-- `is_free` marks a lesson as a preview, readable by anyone. Everything else
-- needs an active row in tbl_course_enrollments. That check belongs to the
-- server, not the page: the API must never return `video_url` for a lesson the
-- viewer has not paid for, or the paywall is a CSS rule and the address of the
-- video is one devtools panel away.
--
-- `order` decides the sequence, matching tbl_post_images and tbl_courses, which
-- both already use a quoted "order" column for the same purpose. Quoted because
-- ORDER is a reserved word.
--
-- Video only, for now: a lesson is a URL the existing PostVideo component
-- plays. A lesson that is written rather than filmed would want a `kind` column
-- and a body beside this one, which is a change to make when it is wanted
-- rather than a nullable column sitting empty until then.

BEGIN;

CREATE TABLE IF NOT EXISTS tbl_lessons (
    id          BIGSERIAL PRIMARY KEY,
    course_id   BIGINT NOT NULL REFERENCES tbl_courses (id),
    title       VARCHAR(150) NOT NULL,
    -- Null while a lesson is listed but has no film yet: the row still gives the
    -- course its shape, and the player says so rather than showing a dead frame.
    video_url   TEXT,
    -- Whole minutes. The old hardcoded list used them and the UI formats them,
    -- so there is nothing to gain from seconds.
    duration_minutes INTEGER,
    -- a preview: watchable without enrolling, which is how a course sells itself
    is_free     BOOLEAN NOT NULL DEFAULT false,
    "order"     INTEGER NOT NULL DEFAULT 0,

    created_by  BIGINT,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_by  BIGINT,
    updated_at  TIMESTAMP,
    deleted_by  BIGINT,
    deleted_at  TIMESTAMP
);

-- every read is "this course's lessons, in order"
CREATE INDEX IF NOT EXISTS idx_lessons_course
    ON tbl_lessons (course_id, "order");

COMMIT;
