package auth

import (
	"net/http"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/services"
	"go.mongodb.org/mongo-driver/mongo"
)

func NewTokenService(secret string, issuer string, ttl time.Duration) (*services.TokenService, error) {
	return services.NewTokenService(secret, issuer, ttl)
}

func newAuthHandler(db *mongo.Database, tokenService *services.TokenService) *handlers.AuthHandler {
	return handlers.NewAuthHandler(services.NewAuthService(repositories.NewAuthRepository(db), tokenService))
}

func HandleRegister(db *mongo.Database) http.HandlerFunc {
	return newAuthHandler(db, nil).HandleRegister()
}

func HandleLogin(db *mongo.Database, tokenService *services.TokenService) http.HandlerFunc {
	return newAuthHandler(db, tokenService).HandleLogin()
}

func HandleRefresh(db *mongo.Database, tokenService *services.TokenService) http.HandlerFunc {
	return newAuthHandler(db, tokenService).HandleRefresh()
}

func HandleLogout(db *mongo.Database) http.HandlerFunc {
	return newAuthHandler(db, nil).HandleLogout()
}

func HandleGetMe(db *mongo.Database) http.HandlerFunc {
	return newAuthHandler(db, nil).HandleGetMe()
}
