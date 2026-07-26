package courses

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type CourseService interface{
	CourseFeed(category string) (*CourseListResponse, *responses.ErrorResponse)
	ShowCourseDetail(courseID int64) (*CourseResponse, *responses.ErrorResponse)
}

type CourseServiceImpl struct{
	CourseRepo CourseRepo
}

func NewCourseServiceImpl(db_pool *sqlx.DB) *CourseServiceImpl{
	return &CourseServiceImpl{
		CourseRepo: NewCourseRepoImpl(db_pool),
	}
}

func (s *CourseServiceImpl) CourseFeed(category string) (*CourseListResponse, *responses.ErrorResponse){
	courses, resp_err := s.CourseRepo.CourseFeed(category)
	if resp_err != nil{
		return nil, resp_err
	}

	return &CourseListResponse{
		Courses: courses,
	}, nil
}

func (s *CourseServiceImpl) ShowCourseDetail(courseID int64) (*CourseResponse, *responses.ErrorResponse){
	course, resp_err := s.CourseRepo.ShowCourseDetail(courseID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CourseResponse{
		Course: *course,
	}, nil
}