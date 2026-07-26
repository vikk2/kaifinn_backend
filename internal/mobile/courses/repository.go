package courses

import (
	"database/sql"
	"errors"
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type CourseRepo interface{
	CourseFeed(category string) ([]CourseSummary, *responses.ErrorResponse)
	ShowCourseDetail(courseID int64) (*Course, *responses.ErrorResponse)
}

type CourseRepoImpl struct{
	db_pool *sqlx.DB
}

func NewCourseRepoImpl(db_pool *sqlx.DB) *CourseRepoImpl{
	return &CourseRepoImpl{
		db_pool: db_pool,
	}
}

func (r *CourseRepoImpl) CourseFeed(category string) ([]CourseSummary, *responses.ErrorResponse){
	var courses []CourseSummary

	query := `SELECT id, title, thumbnail_url, duration_hours, price, enrollment_count, instructor_name FROM tbl_courses WHERE deleted_at IS NULL AND ($1 = '' OR category = $1) ORDER BY created_at DESC`

	if err := r.db_pool.Select(&courses, query, category); err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_courses_failed",
			Err: err,
		}
	}

	return courses, nil
}

func (r *CourseRepoImpl) ShowCourseDetail(courseID int64) (*Course, *responses.ErrorResponse){
	var course Course

	query := `SELECT id, title, description, thumbnail_url, category, duration_hours, price, enrollment_count, instructor_name, instructor_bio FROM tbl_courses WHERE id = $1 AND deleted_at IS NULL`
	
	if err := r.db_pool.Get(&course, query, courseID); err != nil{
		if errors.Is(err, sql.ErrNoRows){
			return nil, &responses.ErrorResponse{
				MessageID: "course_not_found",
				Err: err,
			}
		}
		return nil, &responses.ErrorResponse{
			MessageID: "fetch_course_failed",
			Err: err,
		}
	}

	return &course, nil
}