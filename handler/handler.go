package handler

import (
	// community package
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"

	// internal
	"kaifinn-api/internal/mobile/auth"
	"kaifinn-api/internal/mobile/comments"
	"kaifinn-api/internal/mobile/courses"
	"kaifinn-api/internal/mobile/likes"
	"kaifinn-api/internal/mobile/posts"
	"kaifinn-api/internal/mobile/upload"
	"kaifinn-api/internal/mobile/user"
	webAuth "kaifinn-api/internal/web/auth"
	webComments "kaifinn-api/internal/web/comments"
	webCourses "kaifinn-api/internal/web/courses"
	webLikes "kaifinn-api/internal/web/likes"
	webPosts "kaifinn-api/internal/web/posts"
	webUpload "kaifinn-api/internal/web/upload"
	webUser "kaifinn-api/internal/web/user"
)

type ServiceHandler struct{
	Mobile *MobileService
	Web *WebService
}

func NewServiceHandler(app *fiber.App, db_pool *sqlx.DB) *ServiceHandler{
	return &ServiceHandler{
		Mobile: NewMobileService(app, db_pool),
		Web: NewWebService(app, db_pool),
	}
}

type MobileService struct{
	Auth *auth.MobileAuthRoute
	User *user.MobileUserRoute
	Post *posts.MobilePostRoute
	Like *likes.MobileLikeRoute
	Comment *comments.MobileCommentRoute
	Course *courses.MobileCourseRoute
	Upload *upload.MobileUploadRoute
}

func NewMobileService(app *fiber.App, db_pool *sqlx.DB) *MobileService{
	mobileAuthRoute := auth.NewMobileAuthRoute(app, db_pool)
	mobileUsersRoute := user.NewMobileUserRoute(app, db_pool)
	mobilePostsRoute := posts.NewMobilePostRoute(app, db_pool)
	mobileLikeRoute := likes.NewMobileLikeRoute(app, db_pool)
	mobileCommentRoute := comments.NewMobileCommentRoute(app, db_pool)
	mobileCourseRoute := courses.NewMobileCourseRoute(app, db_pool)
	mobileUploadRoute := upload.NewMobileUploadRoute(app)
	return &MobileService{
		Auth: mobileAuthRoute,
		User: mobileUsersRoute,
		Post: mobilePostsRoute,
		Like: mobileLikeRoute,
		Comment: mobileCommentRoute,
		Course: mobileCourseRoute,
		Upload: mobileUploadRoute,
	}
}

type WebService struct{
	Auth *webAuth.WebAuthRoute
	User *webUser.WebUserRoute
	Post *webPosts.WebPostRoute
	Like *webLikes.WebLikeRoute
	Comment *webComments.WebCommentRoute
	Course *webCourses.WebCourseRoute
	Upload *webUpload.WebUploadRoute
}

func NewWebService(app *fiber.App, db_pool *sqlx.DB) *WebService{
	webAuthRoute := webAuth.NewWebAuthRoute(app, db_pool)
	webUsersRoute := webUser.NewWebUserRoute(app, db_pool)
	webPostsRoute := webPosts.NewWebPostRoute(app, db_pool)
	webLikeRoute := webLikes.NewWebLikeRoute(app, db_pool)
	webCommentRoute := webComments.NewWebCommentRoute(app, db_pool)
	webCourseRoute := webCourses.NewWebCourseRoute(app, db_pool)
	webUploadRoute := webUpload.NewWebUploadRoute(app)
	return &WebService{
		Auth: webAuthRoute,
		User: webUsersRoute,
		Post: webPostsRoute,
		Like: webLikeRoute,
		Comment: webCommentRoute,
		Course: webCourseRoute,
		Upload: webUploadRoute,
	}
}