package auth

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"

	"kaifinn-api/pkg/logs"
	"kaifinn-api/pkg/responses"
)

const sessionCacheTTL = 24 * time.Hour

const cacheTimeout = 200 * time.Millisecond

// key namespace ដាច់ពី web ("session:web:%d") ដូច្នេះ session ទូរស័ព្ទ
// និង session web រស់នៅដោយឡែកពីគ្នា
func sessionKey(userID int64) string {
	return fmt.Sprintf("session:mobile:%d", userID)
}

type AuthService interface {
	Register(req AuthRegisterRequest) (*AuthResponse, *responses.ErrorResponse)
	Login(req AuthLoginRequest) (*AuthResponse, *responses.ErrorResponse)
	CheckSession(loginSession string, userID int64) bool
	Logout(userID int64) *responses.ErrorResponse
}

type AuthServiceImpl struct {
	Repo AuthRepo
	Rdb  *redis.Client
}

func NewAuthServiceImpl(db_pool *sqlx.DB, rdb *redis.Client) *AuthServiceImpl {
	return &AuthServiceImpl{
		Repo: NewAuthRepoImpl(db_pool),
		Rdb:  rdb,
	}
}

func (s *AuthServiceImpl) Register(req AuthRegisterRequest) (*AuthResponse, *responses.ErrorResponse) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "hash_password_failed",
			Err:       err,
		}
	}

	req.Password = string(hash)

	user, resp_err := s.Repo.CreateUser(req)
	if resp_err != nil {
		return nil, resp_err
	}

	loginSession, resp_err := s.startSession(user.ID)
	if resp_err != nil {
		return nil, resp_err
	}

	token, token_err := generateToken(user.ID, loginSession)
	if token_err != nil {
		return nil, token_err
	}

	return &AuthResponse{
		Auth: Auth{
			Token:     token,
			TokenType: "jwt",
		},
	}, nil
}

func (r *AuthServiceImpl) Login(req AuthLoginRequest) (*AuthResponse, *responses.ErrorResponse) {
	user, resp_err := r.Repo.GetUserByUsername(req.Username)
	if resp_err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "invalid_credential",
			Err:       fmt.Errorf("Username or password is incorrect"),
		}
	}

	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, &responses.ErrorResponse{
			MessageID: "invalid_credential",
			Err:       fmt.Errorf("Username or password is incorrect"),
		}
	}

	loginSession, resp_err := r.startSession(user.ID)
	if resp_err != nil {
		return nil, resp_err
	}

	token, token_err := generateToken(user.ID, loginSession)
	if token_err != nil {
		return nil, token_err
	}

	return &AuthResponse{
		Auth: Auth{
			Token:     token,
			TokenType: "jwt",
		},
	}, nil
}

// startSession ចេញ session ថ្មី ហើយធ្វើឲ្យ session ទូរស័ព្ទចាស់លែងប្រើបាន
func (s *AuthServiceImpl) startSession(userID int64) (string, *responses.ErrorResponse) {
	loginSession := uuid.Must(uuid.NewV7()).String()

	if resp_err := s.Repo.UpdateLoginSession(userID, loginSession); resp_err != nil {
		return "", resp_err
	}

	// Cache បរាជ័យមិនមែនជាការចូលដែលបរាជ័យទេ ការពិនិត្យលើកក្រោយនឹងអាន
	// ពី database ហើយបំពេញ cache វិញ
	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	if err := s.Rdb.Set(ctx, sessionKey(userID), loginSession, sessionCacheTTL).Err(); err != nil {
		logs.NewCustomLog("session_cache_write_failed", err.Error(), "warn")
	}

	return loginSession, nil
}

// CheckSession ប្រាប់ថាតើ session ដែល token កាន់ គឺជា session បច្ចុប្បន្នរបស់អ្នកប្រើឬទេ. Redis ជាមុន, database បន្ទាប់ ដូច្នេះ Redis ដាច់ធ្វើឲ្យយឺតបន្តិច
func (s *AuthServiceImpl) CheckSession(loginSession string, userID int64) bool {
	if loginSession == "" {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	cached, err := s.Rdb.Get(ctx, sessionKey(userID)).Result()
	if err == nil {
		return cached == loginSession
	}
	// redis.Nil គ្រាន់តែជា key ដែលផុតកំណត់ ហើយមិនមែនជាកំហុសទេ
	if err != redis.Nil {
		logs.NewCustomLog("session_cache_read_failed", err.Error(), "warn")
	}

	stored, resp_err := s.Repo.GetLoginSession(userID)
	if resp_err != nil || stored == "" || stored != loginSession {
		return false
	}

	// បំពេញ cache វិញ ដើម្បីកុំឲ្យ request បន្ទាប់ត្រូវសួរ database ម្តងទៀត
	if err := s.Rdb.Set(ctx, sessionKey(userID), stored, sessionCacheTTL).Err(); err != nil {
		logs.NewCustomLog("session_cache_write_failed", err.Error(), "warn")
	}

	return true
}

func (s *AuthServiceImpl) Logout(userID int64) *responses.ErrorResponse {
	if resp_err := s.Repo.UpdateLoginSession(userID, ""); resp_err != nil {
		return resp_err
	}

	ctx, cancel := context.WithTimeout(context.Background(), cacheTimeout)
	defer cancel()

	if err := s.Rdb.Del(ctx, sessionKey(userID)).Err(); err != nil {
		logs.NewCustomLog("session_cache_delete_failed", err.Error(), "warn")
	}

	return nil
}

func generateToken(userID int64, loginSession string) (string, *responses.ErrorResponse) {
	secret := os.Getenv("JWT_SECRET_KEY")
	if secret == "" {
		return "", &responses.ErrorResponse{
			MessageID: "missing_jwt_secret",
			Err:       fmt.Errorf("JWT_SECRET_KEY is not set"),
		}
	}

	claims := jwt.MapClaims{
		"user_id":       userID,
		"login_session": loginSession,
		"exp":           time.Now().Add(time.Hour * 24 * 7).Unix(),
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
