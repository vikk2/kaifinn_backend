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
}

type CourseResponse struct{
	Course Course `json:"course"`
}

type CourseListResponse struct{
	Courses []CourseSummary `json:"courses"`
}