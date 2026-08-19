package courses

import (
	"kaifinn-api/pkg/responses"

	"github.com/jmoiron/sqlx"
)

type CourseService interface{
	CourseFeed(category string, viewerID int64) (*CourseListResponse, *responses.ErrorResponse)
	ShowCourseDetail(courseID int64, viewerID int64) (*CourseResponse, *responses.ErrorResponse)
	ToggleSave(userID, courseID int64) (*CourseSaveResponse, *responses.ErrorResponse)
	SavedCourses(userID int64, viewerID int64) (*CourseListResponse, *responses.ErrorResponse)
	ToggleEnrollment(userID, courseID int64) (*CourseEnrollResponse, *responses.ErrorResponse)
	EnrolledCourses(userID int64, viewerID int64) (*CourseListResponse, *responses.ErrorResponse)
}

type CourseServiceImpl struct{
	CourseRepo CourseRepo
}

func NewCourseServiceImpl(db_pool *sqlx.DB) *CourseServiceImpl{
	return &CourseServiceImpl{
		CourseRepo: NewCourseRepoImpl(db_pool),
	}
}

func (s *CourseServiceImpl) CourseFeed(category string, viewerID int64) (*CourseListResponse, *responses.ErrorResponse){
	courses, resp_err := s.CourseRepo.CourseFeed(category, viewerID)
	if resp_err != nil{
		return nil, resp_err
	}

	return &CourseListResponse{
		Courses: courses,
	}, nil
}

func (s *CourseServiceImpl) ShowCourseDetail(courseID int64, viewerID int64) (*CourseResponse, *responses.ErrorResponse){
	course, resp_err := s.CourseRepo.ShowCourseDetail(courseID, viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CourseResponse{
		Course: *course,
	}, nil
}

// ToggleSave រក្សាទុកបើមិនទាន់, ដកចេញបើរក្សាទុករួច — ឆ្លើយថាឈប់ត្រង់ណា
func (s *CourseServiceImpl) ToggleSave(userID, courseID int64) (*CourseSaveResponse, *responses.ErrorResponse){
	saved, resp_err := s.CourseRepo.IsSaved(userID, courseID)
	if resp_err != nil {
		return nil, resp_err
	}

	if saved {
		if err := s.CourseRepo.RemoveSave(userID, courseID); err != nil {
			return nil, err
		}
		return &CourseSaveResponse{Saved: false}, nil
	}

	if err := s.CourseRepo.AddSave(userID, courseID); err != nil {
		return nil, err
	}
	return &CourseSaveResponse{Saved: true}, nil
}

func (s *CourseServiceImpl) SavedCourses(userID int64, viewerID int64) (*CourseListResponse, *responses.ErrorResponse){
	courses, resp_err := s.CourseRepo.ListSaved(userID, viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CourseListResponse{
		Courses: courses,
	}, nil
}

// ToggleEnrollment ចុះឈ្មោះបើមិនទាន់, ដកចេញបើចុះរួច
func (s *CourseServiceImpl) ToggleEnrollment(userID, courseID int64) (*CourseEnrollResponse, *responses.ErrorResponse){
	enrolled, resp_err := s.CourseRepo.IsEnrolled(userID, courseID)
	if resp_err != nil {
		return nil, resp_err
	}

	if enrolled {
		count, err := s.CourseRepo.RemoveEnrollment(userID, courseID)
		if err != nil {
			return nil, err
		}
		return &CourseEnrollResponse{Enrolled: false, EnrollmentCount: count}, nil
	}

	count, err := s.CourseRepo.AddEnrollment(userID, courseID)
	if err != nil {
		return nil, err
	}
	return &CourseEnrollResponse{Enrolled: true, EnrollmentCount: count}, nil
}

func (s *CourseServiceImpl) EnrolledCourses(userID int64, viewerID int64) (*CourseListResponse, *responses.ErrorResponse){
	courses, resp_err := s.CourseRepo.ListEnrolled(userID, viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &CourseListResponse{
		Courses: courses,
	}, nil
}
