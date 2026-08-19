package courses

import (
	"fmt"

	// community package
	"github.com/jmoiron/sqlx"

	// internal package
	"kaifinn-api/pkg/responses"
)

type CourseService interface{
	ListLessons(courseID int64, viewerID int64) (*LessonListResponse, *responses.ErrorResponse)
	ToggleLessonComplete(courseID int64, lessonID int64, userID int64) (*LessonProgressResponse, *responses.ErrorResponse)
	GetLesson(courseID int64, lessonID int64, viewerID int64) (*LessonResponse, *responses.ErrorResponse)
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

	// The paywall. Enrolment used to be granted to anyone who asked, which made
	// `price` a label rather than a condition — this is where a paid course
	// stops being free. Access is granted here only for a course that costs
	// nothing or one this buyer already has a paid order for; everything else
	// is sent to /courses/:id/checkout by the 402 this becomes.
	price, resp_err := s.CourseRepo.CoursePrice(courseID)
	if resp_err != nil {
		return nil, resp_err
	}

	if price > 0 {
		paid, resp_err := s.CourseRepo.HasPaidOrder(userID, courseID)
		if resp_err != nil {
			return nil, resp_err
		}
		if !paid {
			return nil, &responses.ErrorResponse{
				MessageID: "payment_required",
				Err: fmt.Errorf("course %d costs %.2f and user %d has not paid for it", courseID, price, userID),
			}
		}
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

func (s *CourseServiceImpl) ListLessons(courseID int64, viewerID int64) (*LessonListResponse, *responses.ErrorResponse){
	lessons, resp_err := s.CourseRepo.ListLessons(courseID, viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &LessonListResponse{
		Lessons: lessons,
	}, nil
}

func (s *CourseServiceImpl) GetLesson(courseID int64, lessonID int64, viewerID int64) (*LessonResponse, *responses.ErrorResponse){
	lesson, resp_err := s.CourseRepo.GetLesson(courseID, lessonID, viewerID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &LessonResponse{
		Lesson: *lesson,
	}, nil
}

func (s *CourseServiceImpl) ToggleLessonComplete(courseID int64, lessonID int64, userID int64) (*LessonProgressResponse, *responses.ErrorResponse){
	completed, completedCount, lessonCount, resp_err := s.CourseRepo.ToggleLessonComplete(courseID, lessonID, userID)
	if resp_err != nil {
		return nil, resp_err
	}

	return &LessonProgressResponse{
		Completed: completed,
		CompletedCount: completedCount,
		LessonCount: lessonCount,
	}, nil
}
