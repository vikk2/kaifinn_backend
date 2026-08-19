package middleware

import (
	"os"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

type SessionChecker interface {
	CheckSession(loginSession string, userID int64) bool
}

func NewSessionMiddleWare(checker SessionChecker) fiber.Handler {
	secretKey := os.Getenv("JWT_SECRET_KEY")

	return jwtware.New(jwtware.Config{
		SigningKey: jwtware.SigningKey{Key: []byte(secretKey)},
		SuccessHandler: func(c fiber.Ctx) error {
			token := jwtware.FromContext(c)
			claims := token.Claims.(jwt.MapClaims)

			// JSON លេខទាំងអស់មកជា float64 ដូច NewMiddleWare ដែរ
			rawUserID, ok := claims["user_id"].(float64)
			if !ok {
				return unauthorized(c)
			}
			userID := int64(rawUserID)

			loginSession, _ := claims["login_session"].(string)

			if !checker.CheckSession(loginSession, userID) {
				return unauthorized(c)
			}

			c.Locals("user_id", userID)
			c.Locals("login_session", loginSession)

			return c.Next()
		},
		ErrorHandler: func(c fiber.Ctx, err error) error {
			return unauthorized(c)
		},
	})
}


func unauthorized(c fiber.Ctx) error {
	return c.Status(401).JSON(fiber.Map{
		"error": "unauthorized: invalid or missing token",
	})
}
