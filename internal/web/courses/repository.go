package courses

import (
	"database/sql"
	"errors"
	"fmt"
	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type CourseRepo interface{
	ListLessons(courseID int64, viewerID int64) ([]Lesson, *responses.ErrorResponse)
	ToggleLessonComplete(courseID int64, lessonID int64, userID int64) (bool, int, int, *responses.ErrorResponse)
	GetLesson(courseID int64, lessonID int64, viewerID int64) (*Lesson, *responses.ErrorResponse)
	CourseFeed(category string, viewerID int64) ([]CourseSummary, *responses.ErrorResponse)
	ShowCourseDetail(courseID int64, viewerID int64) (*Course, *responses.ErrorResponse)
	IsSaved(userID, courseID int64) (bool, *responses.ErrorResponse)
	AddSave(userID, courseID int64) *responses.ErrorResponse
	RemoveSave(userID, courseID int64) *responses.ErrorResponse
	ListSaved(userID int64, viewerID int64) ([]CourseSummary, *responses.ErrorResponse)
	IsEnrolled(userID, courseID int64) (bool, *responses.ErrorResponse)
	AddEnrollment(userID, courseID int64) (int, *responses.ErrorResponse)
	RemoveEnrollment(userID, courseID int64) (int, *responses.ErrorResponse)
	ListEnrolled(userID int64, viewerID int64) ([]CourseSummary, *responses.ErrorResponse)
	CoursePrice(courseID int64) (float64, *responses.ErrorResponse)
	HasPaidOrder(userID, courseID int64) (bool, *responses.ErrorResponse)
}

type CourseRepoImpl struct{
	db_pool *sqlx.DB
}

func NewCourseRepoImpl(db_pool *sqlx.DB) *CourseRepoImpl{
	return &CourseRepoImpl{
		db_pool: db_pool,
	}
}

func (r *CourseRepoImpl) CourseFeed(category string, viewerID int64) ([]CourseSummary, *responses.ErrorResponse){
	var courses []CourseSummary

	query := `SELECT id, title, thumbnail_url, duration_hours, price, enrollment_count, instructor_name,
			EXISTS (
				SELECT 1 FROM tbl_course_saves s
				WHERE s.user_id = $2 AND s.course_id = tbl_courses.id AND s.deleted_at IS NULL
			) AS is_saved
		FROM tbl_courses WHERE deleted_at IS NULL AND ($1 = '' OR category = $1) ORDER BY created_at DESC`

	if err := r.db_pool.Select(&courses, query, category, viewerID); err != nil {
		logs.NewCustomLog("COURSE_DB_001", fmt.Sprintf("failed to fetch courses for category %q: %v", category, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_courses_failed",
			Err: err,
		}
	}

	return courses, nil
}

const courseProgressColumns = `
			(SELECT COUNT(*) FROM tbl_lessons pl
			 WHERE pl.course_id = %[1]s AND pl.deleted_at IS NULL) AS lesson_count,
			(SELECT COUNT(*) FROM tbl_lessons pl
			 JOIN tbl_lesson_progress pp ON pp.lesson_id = pl.id AND pp.user_id = %[2]s
			 WHERE pl.course_id = %[1]s AND pl.deleted_at IS NULL) AS completed_count`

func (r *CourseRepoImpl) ShowCourseDetail(courseID int64, viewerID int64) (*Course, *responses.ErrorResponse){
	var course Course

	query := `SELECT id, title, description, thumbnail_url, category, duration_hours, price, enrollment_count, instructor_name, instructor_bio,
			EXISTS (
				SELECT 1 FROM tbl_course_saves s
				WHERE s.user_id = $2 AND s.course_id = tbl_courses.id AND s.deleted_at IS NULL
			) AS is_saved,
			EXISTS (
				SELECT 1 FROM tbl_course_enrollments e
				WHERE e.user_id = $2 AND e.course_id = tbl_courses.id AND e.deleted_at IS NULL
			) AS is_enrolled,` +
		fmt.Sprintf(courseProgressColumns, "tbl_courses.id", "$2") + `
		FROM tbl_courses WHERE id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&course, query, courseID, viewerID); err != nil{
		if errors.Is(err, sql.ErrNoRows){
			logs.NewCustomLog("COURSE_DB_002", fmt.Sprintf("course %d not found", courseID), "warn")
			return nil, &responses.ErrorResponse{
				MessageID: "course_not_found",
				Err: err,
			}
		}
		logs.NewCustomLog("COURSE_DB_003", fmt.Sprintf("failed to fetch course %d: %v", courseID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_course_failed",
			Err: err,
		}
	}

	return &course, nil
}

// IsSaved ប្រាប់ថាតើ user រក្សាទុក course នេះហើយឬនៅ
func (r *CourseRepoImpl) IsSaved(userID, courseID int64) (bool, *responses.ErrorResponse){
	var exists int

	query := `SELECT 1 FROM tbl_course_saves WHERE user_id = $1 AND course_id = $2 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&exists, query, userID, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return false, nil
		}
		logs.NewCustomLog("COURSE_DB_004", fmt.Sprintf("failed to check save by user %d on course %d: %v", userID, courseID, err), "error")
		return false, &responses.ErrorResponse{
			MessageID: "check_course_save_failed",
			Err: err,
		}
	}

	return true, nil
}

// AddSave ប្រើ ON CONFLICT ដូច follow — unsave គឺជា soft delete
func (r *CourseRepoImpl) AddSave(userID, courseID int64) *responses.ErrorResponse{
	query := `INSERT INTO tbl_course_saves (user_id, course_id, created_by)
		VALUES ($1, $2, $1)
		ON CONFLICT (user_id, course_id)
		DO UPDATE SET deleted_at = NULL, deleted_by = NULL,
			created_at = NOW(), created_by = $1`

	if _, err := r.db_pool.Exec(query, userID, courseID); err != nil {
		logs.NewCustomLog("COURSE_DB_005", fmt.Sprintf("failed to save course %d for user %d: %v", courseID, userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "save_course_failed",
			Err: err,
		}
	}

	return nil
}

func (r *CourseRepoImpl) RemoveSave(userID, courseID int64) *responses.ErrorResponse{
	query := `UPDATE tbl_course_saves SET deleted_by = $1, deleted_at = NOW()
		WHERE user_id = $1 AND course_id = $2 AND deleted_at IS NULL`

	if _, err := r.db_pool.Exec(query, userID, courseID); err != nil {
		logs.NewCustomLog("COURSE_DB_006", fmt.Sprintf("failed to unsave course %d for user %d: %v", courseID, userID, err), "error")
		return &responses.ErrorResponse{
			MessageID: "unsave_course_failed",
			Err: err,
		}
	}

	return nil
}

// ListSaved គឺជា course ដែល userID រក្សាទុក, ថ្មីមុន.
// is_saved គិតលើ viewer មិនមែនម្ចាស់បញ្ជី
func (r *CourseRepoImpl) ListSaved(userID int64, viewerID int64) ([]CourseSummary, *responses.ErrorResponse){
	var courses []CourseSummary

	query := `SELECT c.id, c.title, c.thumbnail_url, c.duration_hours, c.price, c.enrollment_count, c.instructor_name,
			EXISTS (
				SELECT 1 FROM tbl_course_saves vs
				WHERE vs.user_id = $2 AND vs.course_id = c.id AND vs.deleted_at IS NULL
			) AS is_saved
		FROM tbl_course_saves s
		JOIN tbl_courses c ON c.id = s.course_id
		WHERE s.user_id = $1 AND s.deleted_at IS NULL AND c.deleted_at IS NULL
		ORDER BY s.created_at DESC`

	if err := r.db_pool.Select(&courses, query, userID, viewerID); err != nil {
		logs.NewCustomLog("COURSE_DB_007", fmt.Sprintf("failed to fetch saved courses for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_saved_courses_failed",
			Err: err,
		}
	}

	return courses, nil
}

// IsEnrolled ប្រាប់ថាតើ user ចុះឈ្មោះ course នេះហើយឬនៅ
func (r *CourseRepoImpl) IsEnrolled(userID, courseID int64) (bool, *responses.ErrorResponse){
	var exists int

	query := `SELECT 1 FROM tbl_course_enrollments WHERE user_id = $1 AND course_id = $2 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&exists, query, userID, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows){
			return false, nil
		}
		logs.NewCustomLog("COURSE_DB_008", fmt.Sprintf("failed to check enrollment by user %d on course %d: %v", userID, courseID, err), "error")
		return false, &responses.ErrorResponse{
			MessageID: "check_enrollment_failed",
			Err: err,
		}
	}

	return true, nil
}

// AddEnrollment ចុះឈ្មោះ ហើយរាប់បញ្ចូលក្នុង enrollment_count — លេខដែល
// course បង្ហាញ ត្រូវតែផ្លាស់ប្តូរជាមួយសកម្មភាព មិនមែនរង់ចាំ job ណាមួយ
func (r *CourseRepoImpl) AddEnrollment(userID, courseID int64) (int, *responses.ErrorResponse){
	tx, err := r.db_pool.Beginx()
	if err != nil {
		logs.NewCustomLog("COURSE_DB_009", fmt.Sprintf("failed to open tx for enrollment: %v", err), "error")
		return 0, &responses.ErrorResponse{MessageID: "enroll_course_failed", Err: err}
	}
	defer tx.Rollback()

	insert := `INSERT INTO tbl_course_enrollments (user_id, course_id, created_by)
		VALUES ($1, $2, $1)
		ON CONFLICT (user_id, course_id)
		DO UPDATE SET deleted_at = NULL, deleted_by = NULL,
			created_at = NOW(), created_by = $1`

	if _, err := tx.Exec(insert, userID, courseID); err != nil {
		logs.NewCustomLog("COURSE_DB_010", fmt.Sprintf("failed to enroll user %d on course %d: %v", userID, courseID, err), "error")
		return 0, &responses.ErrorResponse{MessageID: "enroll_course_failed", Err: err}
	}

	var count int
	bump := `UPDATE tbl_courses SET enrollment_count = COALESCE(enrollment_count, 0) + 1
		WHERE id = $1 RETURNING enrollment_count`

	if err := tx.Get(&count, bump, courseID); err != nil {
		logs.NewCustomLog("COURSE_DB_011", fmt.Sprintf("failed to bump enrollment count for course %d: %v", courseID, err), "error")
		return 0, &responses.ErrorResponse{MessageID: "enroll_course_failed", Err: err}
	}

	if err := tx.Commit(); err != nil {
		logs.NewCustomLog("COURSE_DB_012", fmt.Sprintf("failed to commit enrollment: %v", err), "error")
		return 0, &responses.ErrorResponse{MessageID: "enroll_course_failed", Err: err}
	}

	return count, nil
}

// RemoveEnrollment គឺជា soft delete, ហើយដក ១ ចេញពី enrollment_count.
// GREATEST ការពារកុំឱ្យលេខធ្លាក់ក្រោមសូន្យ
func (r *CourseRepoImpl) RemoveEnrollment(userID, courseID int64) (int, *responses.ErrorResponse){
	tx, err := r.db_pool.Beginx()
	if err != nil {
		logs.NewCustomLog("COURSE_DB_013", fmt.Sprintf("failed to open tx for unenroll: %v", err), "error")
		return 0, &responses.ErrorResponse{MessageID: "unenroll_course_failed", Err: err}
	}
	defer tx.Rollback()

	remove := `UPDATE tbl_course_enrollments SET deleted_by = $1, deleted_at = NOW()
		WHERE user_id = $1 AND course_id = $2 AND deleted_at IS NULL`

	if _, err := tx.Exec(remove, userID, courseID); err != nil {
		logs.NewCustomLog("COURSE_DB_014", fmt.Sprintf("failed to unenroll user %d from course %d: %v", userID, courseID, err), "error")
		return 0, &responses.ErrorResponse{MessageID: "unenroll_course_failed", Err: err}
	}

	var count int
	drop := `UPDATE tbl_courses SET enrollment_count = GREATEST(COALESCE(enrollment_count, 0) - 1, 0)
		WHERE id = $1 RETURNING enrollment_count`

	if err := tx.Get(&count, drop, courseID); err != nil {
		logs.NewCustomLog("COURSE_DB_015", fmt.Sprintf("failed to drop enrollment count for course %d: %v", courseID, err), "error")
		return 0, &responses.ErrorResponse{MessageID: "unenroll_course_failed", Err: err}
	}

	if err := tx.Commit(); err != nil {
		logs.NewCustomLog("COURSE_DB_016", fmt.Sprintf("failed to commit unenroll: %v", err), "error")
		return 0, &responses.ErrorResponse{MessageID: "unenroll_course_failed", Err: err}
	}

	return count, nil
}

// CoursePrice គឺជាតម្លៃបច្ចុប្បន្ន — អ្វីដែលសម្រេចថា course នេះត្រូវការការទូទាត់ឬអត់
func (r *CourseRepoImpl) CoursePrice(courseID int64) (float64, *responses.ErrorResponse){
	var price float64

	query := `SELECT COALESCE(price, 0) FROM tbl_courses WHERE id = $1 AND deleted_at IS NULL`

	if err := r.db_pool.Get(&price, query, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, &responses.ErrorResponse{
				MessageID: "course_not_found",
				Err: fmt.Errorf("course %d does not exist", courseID),
			}
		}
		logs.NewCustomLog("COURSE_DB_018", fmt.Sprintf("failed to read price of course %d: %v", courseID, err), "error")
		return 0, &responses.ErrorResponse{MessageID: "fetch_course_failed", Err: err}
	}

	return price, nil
}

// HasPaidOrder ប្រាប់ថាតើ user នេះបានទិញ course នេះហើយឬនៅ.
//
// The receipt outlives the enrolment on purpose: someone who buys a course,
// leaves it, and comes back is not asked to pay a second time. That is why the
// gate reads an order rather than trusting that a missing enrolment means a
// missing purchase.
func (r *CourseRepoImpl) HasPaidOrder(userID, courseID int64) (bool, *responses.ErrorResponse){
	var one int

	query := `SELECT 1 FROM tbl_course_orders
		WHERE user_id = $1 AND course_id = $2 AND status = 'paid' AND deleted_at IS NULL
		LIMIT 1`

	if err := r.db_pool.Get(&one, query, userID, courseID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		logs.NewCustomLog("COURSE_DB_019", fmt.Sprintf("failed to check paid orders for user %d on course %d: %v", userID, courseID, err), "error")
		return false, &responses.ErrorResponse{MessageID: "fetch_course_failed", Err: err}
	}

	return true, nil
}

// ListEnrolled គឺជា course ដែល userID បានចុះឈ្មោះ, ថ្មីមុន.
// is_saved គិតលើ viewer មិនមែនម្ចាស់បញ្ជី
func (r *CourseRepoImpl) ListEnrolled(userID int64, viewerID int64) ([]CourseSummary, *responses.ErrorResponse){
	var courses []CourseSummary

	query := `SELECT c.id, c.title, c.thumbnail_url, c.duration_hours, c.price, c.enrollment_count, c.instructor_name,
			EXISTS (
				SELECT 1 FROM tbl_course_saves vs
				WHERE vs.user_id = $2 AND vs.course_id = c.id AND vs.deleted_at IS NULL
			) AS is_saved,` +
		fmt.Sprintf(courseProgressColumns, "c.id", "$2") + `
		FROM tbl_course_enrollments e
		JOIN tbl_courses c ON c.id = e.course_id
		WHERE e.user_id = $1 AND e.deleted_at IS NULL AND c.deleted_at IS NULL
		ORDER BY e.created_at DESC`

	if err := r.db_pool.Select(&courses, query, userID, viewerID); err != nil {
		logs.NewCustomLog("COURSE_DB_017", fmt.Sprintf("failed to fetch enrolled courses for user %d: %v", userID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_enrolled_courses_failed",
			Err: err,
		}
	}

	return courses, nil
}

// The gate, written once and shared by both lesson reads: a lesson is open when
// it is a free preview or the viewer holds an enrolment. Kept as SQL rather than
// a Go check so the column and the flag can never disagree — the same expression
// decides both whether to hand over the URL and what `locked` says.
const lessonAccess = `(l.is_free OR EXISTS (
		SELECT 1 FROM tbl_course_enrollments e
		WHERE e.course_id = l.course_id AND e.user_id = $2 AND e.deleted_at IS NULL
	))`

const lessonSelect = `SELECT
		l.id, l.course_id, l.title, l.duration_minutes, l.is_free, l."order",
		CASE WHEN ` + lessonAccess + ` THEN l.video_url ELSE NULL END AS video_url,
		NOT ` + lessonAccess + ` AS locked,
		EXISTS (
			SELECT 1 FROM tbl_lesson_progress p
			WHERE p.lesson_id = l.id AND p.user_id = $2
		) AS completed
	FROM tbl_lessons l
	WHERE l.course_id = $1 AND l.deleted_at IS NULL`

// A course's lessons, in order. Locked ones are still listed — the list is how a
// course sells itself, so the titles and running times are public and only the
// film behind them is not.
func (r *CourseRepoImpl) ListLessons(courseID int64, viewerID int64) ([]Lesson, *responses.ErrorResponse){
	// non-nil so a course with no lessons serialises to [] instead of null
	lessons := []Lesson{}

	query := lessonSelect + ` ORDER BY l."order" ASC, l.id ASC`

	if err := r.db_pool.Select(&lessons, query, courseID, viewerID); err != nil{
		logs.NewCustomLog("COURSE_DB_020", fmt.Sprintf("failed to list lessons for course %d: %v", courseID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_lessons_failed",
			Err: err,
		}
	}

	return lessons, nil
}

// One lesson, for the player. Refused outright when locked rather than returned
// without its URL: the list is where a locked lesson is discovered, and a player
// that opened one would be a paywall the viewer had already walked through.
func (r *CourseRepoImpl) GetLesson(courseID int64, lessonID int64, viewerID int64) (*Lesson, *responses.ErrorResponse){
	var lesson Lesson

	query := lessonSelect + ` AND l.id = $3`

	if err := r.db_pool.Get(&lesson, query, courseID, viewerID, lessonID); err != nil{
		if errors.Is(err, sql.ErrNoRows){
			return nil, &responses.ErrorResponse{
				MessageID: "lesson_not_found",
				Err: fmt.Errorf("no lesson %d on course %d", lessonID, courseID),
			}
		}
		logs.NewCustomLog("COURSE_DB_021", fmt.Sprintf("failed to fetch lesson %d: %v", lessonID, err), "error")
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_lesson_failed",
			Err: err,
		}
	}

	if lesson.Locked {
		return nil, &responses.ErrorResponse{
			MessageID: "lesson_locked",
			Err: fmt.Errorf("lesson %d needs an enrolment", lessonID),
		}
	}

	return &lesson, nil
}

// Marks a lesson finished, or unmarks it. Returns where the course stands after
// the change so the caller does not have to re-read the whole list for a tick.
//
// Access is checked through GetLesson rather than repeated here: that is the one
// place that decides whether a lesson is open to a viewer, and a second copy of
// the rule is a second thing to get wrong. It also means marking a lesson you
// have not bought is refused with the same `lesson_locked` the player gets.
func (r *CourseRepoImpl) ToggleLessonComplete(courseID int64, lessonID int64, userID int64) (bool, int, int, *responses.ErrorResponse){
	lesson, resp_err := r.GetLesson(courseID, lessonID, userID)
	if resp_err != nil {
		return false, 0, 0, resp_err
	}

	if lesson.Completed {
		if _, err := r.db_pool.Exec(
			`DELETE FROM tbl_lesson_progress WHERE user_id = $1 AND lesson_id = $2`, userID, lessonID); err != nil {
			logs.NewCustomLog("COURSE_DB_022", fmt.Sprintf("failed to unmark lesson %d for user %d: %v", lessonID, userID, err), "error")
			return false, 0, 0, &responses.ErrorResponse{MessageID: "lesson_progress_failed", Err: err}
		}
	} else {
		// ON CONFLICT rather than a check first: marking twice is the same fact,
		// and two clicks in flight at once must not fail the second one.
		if _, err := r.db_pool.Exec(
			`INSERT INTO tbl_lesson_progress (user_id, lesson_id) VALUES ($1, $2)
			 ON CONFLICT (user_id, lesson_id) DO NOTHING`, userID, lessonID); err != nil {
			logs.NewCustomLog("COURSE_DB_023", fmt.Sprintf("failed to mark lesson %d for user %d: %v", lessonID, userID, err), "error")
			return false, 0, 0, &responses.ErrorResponse{MessageID: "lesson_progress_failed", Err: err}
		}
	}

	completed, total, count_err := r.courseProgress(courseID, userID)
	if count_err != nil {
		return false, 0, 0, count_err
	}

	return !lesson.Completed, completed, total, nil
}

// How many of a course's lessons the viewer has finished, and how many there
// are. One round trip for both, since they are only ever wanted together.
func (r *CourseRepoImpl) courseProgress(courseID int64, userID int64) (int, int, *responses.ErrorResponse){
	var row struct{
		Completed int `db:"completed"`
		Total int `db:"total"`
	}

	query := `SELECT
			COUNT(*) AS total,
			COUNT(p.lesson_id) AS completed
		FROM tbl_lessons l
		LEFT JOIN tbl_lesson_progress p ON p.lesson_id = l.id AND p.user_id = $2
		WHERE l.course_id = $1 AND l.deleted_at IS NULL`

	if err := r.db_pool.Get(&row, query, courseID, userID); err != nil {
		logs.NewCustomLog("COURSE_DB_024", fmt.Sprintf("failed to count progress on course %d: %v", courseID, err), "error")
		return 0, 0, &responses.ErrorResponse{MessageID: "lesson_progress_failed", Err: err}
	}

	return row.Completed, row.Total, nil
}
