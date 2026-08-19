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
			) AS is_enrolled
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

// ListEnrolled គឺជា course ដែល userID បានចុះឈ្មោះ, ថ្មីមុន.
// is_saved គិតលើ viewer មិនមែនម្ចាស់បញ្ជី
func (r *CourseRepoImpl) ListEnrolled(userID int64, viewerID int64) ([]CourseSummary, *responses.ErrorResponse){
	var courses []CourseSummary

	query := `SELECT c.id, c.title, c.thumbnail_url, c.duration_hours, c.price, c.enrollment_count, c.instructor_name,
			EXISTS (
				SELECT 1 FROM tbl_course_saves vs
				WHERE vs.user_id = $2 AND vs.course_id = c.id AND vs.deleted_at IS NULL
			) AS is_saved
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
