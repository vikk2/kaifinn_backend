package handler

import (
	// community package
	"github.com/gofiber/fiber/v3"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	// internal
	"kaifinn-api/internal/mobile/articles"
	"kaifinn-api/internal/mobile/auth"
	"kaifinn-api/internal/mobile/comments"
	"kaifinn-api/internal/mobile/courses"
	"kaifinn-api/internal/mobile/follows"
	"kaifinn-api/internal/mobile/likes"
	mobileLinks "kaifinn-api/internal/mobile/links"
	mobileNotifications "kaifinn-api/internal/mobile/notifications"
	"kaifinn-api/internal/mobile/posts"
	"kaifinn-api/internal/mobile/share"
	"kaifinn-api/internal/mobile/upload"
	"kaifinn-api/internal/mobile/user"
	webArticles "kaifinn-api/internal/web/articles"
	webAuth "kaifinn-api/internal/web/auth"
	webComments "kaifinn-api/internal/web/comments"
	webCourses "kaifinn-api/internal/web/courses"
	webFollows "kaifinn-api/internal/web/follows"
	webLikes "kaifinn-api/internal/web/likes"
	webLinks "kaifinn-api/internal/web/links"
	webNotifications "kaifinn-api/internal/web/notifications"
	webPayments "kaifinn-api/internal/web/payments"
	webPosts "kaifinn-api/internal/web/posts"
	webShare "kaifinn-api/internal/web/share"
	webUpload "kaifinn-api/internal/web/upload"
	webUser "kaifinn-api/internal/web/user"
	"kaifinn-api/pkg/middleware"
)

type ServiceHandler struct{
	Mobile *MobileService
	Web *WebService
}

func NewServiceHandler(app *fiber.App, db_pool *sqlx.DB, rds *redis.Client) *ServiceHandler{
	return &ServiceHandler{
		Mobile: NewMobileService(app, db_pool, rds),
		Web: NewWebService(app, db_pool, rds),
	}
}

type MobileService struct{
	Auth *auth.MobileAuthRoute
	User *user.MobileUserRoute
	Post *posts.MobilePostRoute
	Like *likes.MobileLikeRoute
	Comment *comments.MobileCommentRoute
	Follow *follows.MobileFollowRoute
	Course *courses.MobileCourseRoute
	Upload *upload.MobileUploadRoute
	Share *share.MobileShareRoute
	Article *articles.MobileArticleRoute
	Link *mobileLinks.MobileLinkRoute
	Notification *mobileNotifications.MobileNotificationRoute
}

func NewMobileService(app *fiber.App, db_pool *sqlx.DB, rds *redis.Client) *MobileService{
	sessions := auth.NewAuthServiceImpl(db_pool, rds)
	mw := middleware.NewSessionMiddleWare(sessions)

	mobileAuthRoute := auth.NewMobileAuthRoute(app, db_pool, rds, mw)
	mobileUsersRoute := user.NewMobileUserRoute(app, db_pool, mw)
	mobilePostsRoute := posts.NewMobilePostRoute(app, db_pool, mw)
	mobileLikeRoute := likes.NewMobileLikeRoute(app, db_pool, mw)
	mobileCommentRoute := comments.NewMobileCommentRoute(app, db_pool, mw)
	mobileFollowRoute := follows.NewMobileFollowRoute(app, db_pool, mw)
	mobileCourseRoute := courses.NewMobileCourseRoute(app, db_pool, mw)
	mobileUploadRoute := upload.NewMobileUploadRoute(app, mw)
	mobileShareRoute := share.NewMobileShareRoute(app, db_pool, mw)
	mobileArticleRoute := articles.NewMobileArticleRoute(app, db_pool, mw)
	mobileLinkRoute := mobileLinks.NewMobileLinkRoute(app, mw)
	mobileNotificationRoute := mobileNotifications.NewMobileNotificationRoute(app, db_pool, mw)
	return &MobileService{
		Auth: mobileAuthRoute,
		User: mobileUsersRoute,
		Post: mobilePostsRoute,
		Like: mobileLikeRoute,
		Comment: mobileCommentRoute,
		Follow: mobileFollowRoute,
		Course: mobileCourseRoute,
		Upload: mobileUploadRoute,
		Share: mobileShareRoute,
		Article: mobileArticleRoute,
		Link: mobileLinkRoute,
		Notification: mobileNotificationRoute,
	}
}

type WebService struct{
	Auth *webAuth.WebAuthRoute
	User *webUser.WebUserRoute
	Post *webPosts.WebPostRoute
	Like *webLikes.WebLikeRoute
	Comment *webComments.WebCommentRoute
	Follow *webFollows.WebFollowRoute
	Course *webCourses.WebCourseRoute
	Payment *webPayments.WebPaymentRoute
	Upload *webUpload.WebUploadRoute
	Share *webShare.WebShareRoute
	Article *webArticles.WebArticleRoute
	Link *webLinks.WebLinkRoute
	Notification *webNotifications.WebNotificationRoute
}

func NewWebService(app *fiber.App, db_pool *sqlx.DB, rds *redis.Client) *WebService{
	sessions := webAuth.NewAuthServiceImpl(db_pool, rds)
	mw := middleware.NewSessionMiddleWare(sessions)

	webAuthRoute := webAuth.NewWebAuthRoute(app, db_pool, rds, mw)
	webUsersRoute := webUser.NewWebUserRoute(app, db_pool, mw)
	webPostsRoute := webPosts.NewWebPostRoute(app, db_pool, mw)
	webLikeRoute := webLikes.NewWebLikeRoute(app, db_pool, mw)
	webCommentRoute := webComments.NewWebCommentRoute(app, db_pool, mw)
	webFollowRoute := webFollows.NewWebFollowRoute(app, db_pool, mw)
	webCourseRoute := webCourses.NewWebCourseRoute(app, db_pool, mw)
	webPaymentRoute := webPayments.NewWebPaymentRoute(app, db_pool, mw)
	webUploadRoute := webUpload.NewWebUploadRoute(app, mw)
	webShareRoute := webShare.NewWebShareRoute(app, db_pool, mw)
	webArticleRoute := webArticles.NewWebArticleRoute(app, db_pool, mw)
	webLinkRoute := webLinks.NewWebLinkRoute(app, mw)
	webNotificationRoute := webNotifications.NewWebNotificationRoute(app, db_pool, mw)
	return &WebService{
		Auth: webAuthRoute,
		User: webUsersRoute,
		Post: webPostsRoute,
		Like: webLikeRoute,
		Comment: webCommentRoute,
		Follow: webFollowRoute,
		Course: webCourseRoute,
		Payment: webPaymentRoute,
		Upload: webUploadRoute,
		Share: webShareRoute,
		Article: webArticleRoute,
		Link: webLinkRoute,
		Notification: webNotificationRoute,
	}
}