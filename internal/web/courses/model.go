package courses

import "time"

// មើលcourse ជា detail
type Course struct {
	ID int64     `db:"id" json:"id"`
	Title string    `db:"title" json:"title"`
	Description *string   `db:"description" json:"description"`
	ThumbnailURL *string   `db:"thumbnail_url" json:"thumbnail_url"`
	Category *string   `db:"category" json:"categoy"`
	Price float64   `db:"price" json:"price"`
	DurationHours *float64  `db:"duration_hours" json:"duration_hours"`
	EnrollmentCount int       `db:"enrollment_count" json:"enrollment_count"`
	InstructorName *string   `db:"instructor_name" json:"instructor_name"`
	InstructorBio *string   `db:"instructor_bio" json:"instructor_bio"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	IsSaved bool      `db:"is_saved" json:"is_saved"`
	IsEnrolled bool   `db:"is_enrolled" json:"is_enrolled"`
	// how far through it the viewer is. Zero for a stranger, which is also what
	// an enrolled learner who has watched nothing sees.
	LessonCount int   `db:"lesson_count" json:"lesson_count"`
	CompletedCount int `db:"completed_count" json:"completed_count"`
}

// show on feed
type CourseSummary struct{
	ID int64 `db:"id" json:"id"`
	Title string `db:"title" json:"title"`
	ThumbnailURL *string `db:"thumbnail_url" json:"thumbnail_url"`
	DurationHours *float64 `db:"duration_hours" json:"duration_hours"`
	Price float64 `db:"price" json:"price"`
	EnrollmentCount int `db:"enrollment_count" json:"enrollment_count"`
	InstructorName *string   `db:"instructor_name" json:"instructor_name"`
	IsSaved bool `db:"is_saved" json:"is_saved"`
	// carried on the summary too, so the profile's course cards can show a bar
	// without a request each
	LessonCount int `db:"lesson_count" json:"lesson_count"`
	CompletedCount int `db:"completed_count" json:"completed_count"`
}

// រក្សាទុក course សម្រាប់ពេលក្រោយ មិនទាន់ចុះឈ្មោះទេ
type CourseSaveResponse struct{
	Saved bool `json:"saved"`
}


type CourseEnrollResponse struct{
	Enrolled bool `json:"enrolled"`
	EnrollmentCount int `json:"enrollment_count"`
}

// One lesson of a course.
//
// `VideoURL` is nil whenever `Locked` is true, and the query is what nulls it —
// see ListLessons. Doing it there rather than here means no future caller can
// forget to, and the address of a paid video never reaches a browser that has
// not paid for it.
type Lesson struct{
	ID int64 `db:"id" json:"id"`
	CourseID int64 `db:"course_id" json:"course_id"`
	Title string `db:"title" json:"title"`
	DurationMinutes *int `db:"duration_minutes" json:"duration_minutes"`
	IsFree bool `db:"is_free" json:"is_free"`
	Order int `db:"order" json:"order"`
	// null when locked, and null when the lesson simply has no film yet — the
	// player tells those apart by `locked`
	VideoURL *string `db:"video_url" json:"video_url"`
	// not free, and the viewer is not enrolled
	Locked bool `db:"locked" json:"locked"`
	// the viewer has marked it finished
	Completed bool `db:"completed" json:"completed"`
}

type LessonProgressResponse struct{
	Completed bool `json:"completed"`
	// the course's tally after the change, so the bar and the rail can move
	// with the tick rather than waiting for a reload
	CompletedCount int `json:"completed_count"`
	LessonCount int `json:"lesson_count"`
}

type LessonListResponse struct{
	Lessons []Lesson `json:"lessons"`
}

type LessonResponse struct{
	Lesson Lesson `json:"lesson"`
}

type CourseResponse struct{
	Course Course `json:"course"`
}

type CourseListResponse struct{
	Courses []CourseSummary `json:"courses"`
}