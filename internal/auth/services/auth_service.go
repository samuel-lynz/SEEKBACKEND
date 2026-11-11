package services

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/repositories"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

const RefreshTokenTTL = 30 * 24 * time.Hour

type AuthService struct {
	repo         *repositories.AuthRepository
	tokenService *TokenService
}

func NewAuthService(repo *repositories.AuthRepository, tokenService *TokenService) *AuthService {
	return &AuthService{repo: repo, tokenService: tokenService}
}

func (s *AuthService) RegisterUser(ctx context.Context, emailRaw, password string) (models.User, error) {
	email, err := NormalizeEmail(emailRaw)
	if err != nil || len(password) < 12 || len(password) > 72 {
		return models.User{}, errors.New("valid email and password of 12 to 72 bytes are required")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, errors.New("failed to create account")
	}

	user := models.User{
		ID:           "user_" + primitive.NewObjectID().Hex(),
		Email:        email,
		PasswordHash: string(passwordHash),
		Status:       "active",
		Capabilities: []string{},
		CreatedAt:    time.Now().UTC(),
	}

	if err := s.repo.InsertUser(ctx, user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return models.User{}, errors.New("an account with this email already exists")
		}
		return models.User{}, errors.New("failed to create account")
	}

	return user, nil
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

func (s *AuthService) LoginUser(ctx context.Context, emailRaw, password string) (TokenPair, error) {
	email, err := NormalizeEmail(emailRaw)
	if err != nil || password == "" {
		return TokenPair{}, errors.New("invalid email or password")
	}
	if s.tokenService == nil {
		return TokenPair{}, errors.New("authentication is not configured")
	}

	user, err := s.repo.FindUserByEmail(ctx, email)
	if err != nil || (user.Status != "" && user.Status != "active") ||
		bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return TokenPair{}, errors.New("invalid email or password")
	}

	return s.CreateSessionTokens(ctx, user)
}

func (s *AuthService) RefreshSession(ctx context.Context, refreshTokenInput string) (TokenPair, error) {
	if refreshTokenInput == "" {
		return TokenPair{}, errors.New("refresh_token is required")
	}
	if s.tokenService == nil {
		return TokenPair{}, errors.New("authentication is not configured")
	}

	now := time.Now().UTC()
	oldTokenHash := HashRefreshToken(refreshTokenInput)

	session, err := s.repo.FindActiveSession(ctx, oldTokenHash, now)
	if err != nil {
		return TokenPair{}, errors.New("refresh token is invalid or expired")
	}

	user, err := s.repo.FindUserByID(ctx, session.UserID)
	if err != nil || (user.Status != "" && user.Status != "active") {
		return TokenPair{}, errors.New("user account is unavailable")
	}

	newRefreshToken, err := GenerateRefreshToken()
	if err != nil {
		return TokenPair{}, errors.New("failed to refresh session")
	}

	newAccessToken, err := s.tokenService.IssueSessionToken(SessionUser{UserID: user.ID, Capabilities: user.Capabilities}, session.ID)
	if err != nil {
		return TokenPair{}, errors.New("failed to refresh session")
	}

	matchedCount, err := s.repo.UpdateSessionTokenHash(ctx, session.ID, oldTokenHash, HashRefreshToken(newRefreshToken), now.Add(RefreshTokenTTL), now)
	if err != nil || matchedCount != 1 {
		return TokenPair{}, errors.New("refresh token is invalid or expired")
	}

	return TokenPair{AccessToken: newAccessToken, RefreshToken: newRefreshToken}, nil
}

func (s *AuthService) LogoutSession(ctx context.Context, userID string, refreshTokenInput string) error {
	if refreshTokenInput == "" {
		return errors.New("refresh_token is required")
	}
	return s.repo.DeleteSession(ctx, userID, HashRefreshToken(refreshTokenInput))
}

func (s *AuthService) CreateSessionTokens(ctx context.Context, user models.User) (TokenPair, error) {
	refreshToken, err := GenerateRefreshToken()
	if err != nil {
		return TokenPair{}, errors.New("failed to create session")
	}

	now := time.Now().UTC()
	sessionID := primitive.NewObjectID().Hex()
	session := models.AuthSession{
		ID:        sessionID,
		UserID:    user.ID,
		TokenHash: HashRefreshToken(refreshToken),
		ExpiresAt: now.Add(RefreshTokenTTL),
		CreatedAt: now,
	}

	if err := s.repo.InsertSession(ctx, session); err != nil {
		return TokenPair{}, errors.New("failed to create session")
	}

	accessToken, err := s.tokenService.IssueSessionToken(SessionUser{UserID: user.ID, Capabilities: user.Capabilities}, session.ID)
	if err != nil {
		_ = s.repo.DeleteSessionByID(ctx, session.ID)
		return TokenPair{}, errors.New("failed to issue access token")
	}

	return TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func NormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", fmt.Errorf("invalid email")
	}
	return email, nil
}

func GenerateRefreshToken() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func HashRefreshToken(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}
