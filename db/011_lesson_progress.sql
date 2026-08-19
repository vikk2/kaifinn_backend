-- Which lessons a learner has finished.
--
-- One row per (user, lesson), written when they mark it complete and removed
-- when they unmark it. A row's existence IS the completion — there is no
-- boolean to keep in step with it, and no way to represent "completed = false"
-- twice.
--
-- Not merged into tbl_course_enrollments: enrolling is one fact about a course,
-- and this is many facts about its lessons. The two also have different
-- lifetimes — leaving a course should not necessarily erase what was watched.
--
-- `course_id` is deliberately ABSENT even though "how far through this course am
-- I" is the main question asked of this table. It is reachable through
-- tbl_lessons, which already indexes by course, and copying it here would be a
-- second place for a lesson's course to be recorded — one that a moved lesson
-- would silently contradict.

BEGIN;

CREATE TABLE IF NOT EXISTS tbl_lesson_progress (
    user_id      BIGINT NOT NULL,
    lesson_id    BIGINT NOT NULL REFERENCES tbl_lessons (id),
    completed_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- One completion per lesson per learner. Marking twice is the same fact,
    -- not two, so the insert can lean on this instead of checking first.
    PRIMARY KEY (user_id, lesson_id)
);

-- "which of this user's lessons are done", which is how both the rail's ticks
-- and every progress count are read. The primary key already leads with
-- user_id, so this exists for the reverse: counting a lesson's completions.
CREATE INDEX IF NOT EXISTS idx_lesson_progress_lesson
    ON tbl_lesson_progress (lesson_id);

COMMIT;
