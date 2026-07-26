package auth

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"

	"kaifinn-api/pkg/responses"
)

type AuthService interface{
	Register(req AuthRegisterRequest) (*AuthResponse, *responses.ErrorResponse)
	Login(req AuthLoginRequest) (*AuthResponse, *responses.ErrorResponse)
}

type AuthServiceImpl struct{
	Repo AuthRepo
}

func NewAuthServiceImpl(db_pool *sqlx.DB) *AuthServiceImpl{
	return &AuthServiceImpl{
		Repo: NewAuthRepoImpl(db_pool),
	}
}

func (s *AuthServiceImpl) Register(req AuthRegisterRequest) (*AuthResponse, *responses.ErrorResponse){
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "hash_password_failed",
			Err: err,
		}
	}

	req.Password = string(hash)

	user, resp_err := s.Repo.CreateUser(req)
	if resp_err != nil {
		return nil, resp_err
	}

	token, token_err := generateToken(user.ID)
	if token_err != nil {
		return nil, token_err
	}

	return &AuthResponse{
		Auth: Auth{
			Token: token,
			TokenType: "jwt",
		},
	}, nil
}

func (r *AuthServiceImpl) Login(req AuthLoginRequest) (*AuthResponse, *responses.ErrorResponse){
	user, resp_err := r.Repo.GetUserByUsername(req.Username)
	if resp_err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "invalid_credential",
			Err: resp_err.Err,
		}
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) 
	if err != nil{
		return nil, &responses.ErrorResponse{
			MessageID: "invalid_credential",
			Err: fmt.Errorf("username or password is incorrect"),
		}
	}

	token, token_err := generateToken(user.ID)
	if token_err != nil {
		return nil, token_err
	}

	return &AuthResponse{
		Auth: Auth{
			Token: token,
			TokenType: "jwt",
		},
	}, nil
}

func generateToken(userID int64) (string, *responses.ErrorResponse) {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return "", &responses.ErrorResponse{
			MessageID: "missing_jwt_secret",
			Err:       fmt.Errorf("JWT_SECRET_KEY is not set"),
		}
	}

	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24 * 7).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", &responses.ErrorResponse{
			MessageID: "token_generation_failed",
			Err:       err,
		}
	}

	return signedToken, nil
}