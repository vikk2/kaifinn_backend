package middleware

import (
	"os"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func NewMiddleWare() fiber.Handler{
  secretKey := os.Getenv("JWT_SECRET_KEY") // get secret key from .env

  return jwtware.New(jwtware.Config{ // read authorization and extract "bearer" from header
    SigningKey: jwtware.SigningKey{Key: []byte(secretKey)}, // verify the token with secret key
    SuccessHandler: func(c fiber.Ctx) error { // if it passes
      token := jwtware.FromContext(c) // get token that store somewhere in c
      claims := token.Claims.(jwt.MapClaims) // claim the payload data inside the token

      userID := int64(claims["user_id"].(float64)) // and get only user_id 
      c.Locals("user_id", userID) // store it 

      return c.Next() // continue to the handler
    },
    ErrorHandler: func(c fiber.Ctx, err error) error { // if verify fail
      return c.Status(401).JSON(fiber.Map{ // return error with 401 status code and stop here, never pass to handler
        "error": "unauthorized: invalid or missing token",
      })
    },
  })
}