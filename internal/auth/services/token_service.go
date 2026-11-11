package services

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type SessionUser struct {
	UserID       string
	Capabilities []string
}

type tokenClaims struct {
	Capabilities []string `json:"capabilities"`
	SessionID    string   `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

type TokenService struct {
	signingKey []byte
	issuer     string
	ttl        time.Duration
	sessions   *mongo.Collection
}

func NewTokenService(secret, issuer string, ttl time.Duration) (*TokenService, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}
	if strings.TrimSpace(issuer) == "" {
		return nil, errors.New("JWT issuer must not be empty")
	}
	if ttl <= 0 {
		return nil, errors.New("JWT access token TTL must be positive")
	}

	return &TokenService{
		signingKey: []byte(secret),
		issuer:     issuer,
		ttl:        ttl,
	}, nil
}

func (s *TokenService) IssueToken(user SessionUser) (string, error) {
	return s.issueToken(user, "")
}

func (s *TokenService) IssueSessionToken(user SessionUser, sessionID string) (string, error) {
	if strings.TrimSpace(sessionID) == "" {
		return "", errors.New("session ID must not be empty")
	}
	return s.issueToken(user, sessionID)
}

func (s *TokenService) SetSessionCollection(collection *mongo.Collection) {
	s.sessions = collection
}

func (s *TokenService) issueToken(user SessionUser, sessionID string) (string, error) {
	userID := strings.TrimSpace(user.UserID)
	if userID == "" {
		return "", errors.New("user ID must not be empty")
	}

	now := time.Now()
	claims := tokenClaims{
		Capabilities: user.Capabilities,
		SessionID:    sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.signingKey)
}

type contextKey string

const UserContextKey contextKey = "user"

func (s *TokenService) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			http.Error(w, `{"error":"missing or invalid token"}`, http.StatusUnauthorized)
			return
		}

		claims := &tokenClaims{}
		token, err := jwt.ParseWithClaims(
			parts[1],
			claims,
			func(token *jwt.Token) (any, error) {
				if token.Method != jwt.SigningMethodHS256 {
					return nil, errors.New("unexpected signing method")
				}
				return s.signingKey, nil
			},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(s.issuer),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
		)
		if err != nil || token == nil || !token.Valid || strings.TrimSpace(claims.Subject) == "" {
			http.Error(w, `{"error":"missing or invalid token"}`, http.StatusUnauthorized)
			return
		}
		if claims.SessionID != "" {
			if s.sessions == nil {
				http.Error(w, `{"error":"session validation is unavailable"}`, http.StatusServiceUnavailable)
				return
			}
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			err := s.sessions.FindOne(ctx, bson.M{
				"_id":        claims.SessionID,
				"user_id":    claims.Subject,
				"expires_at": bson.M{"$gt": time.Now().UTC()},
			}).Err()
			if errors.Is(err, mongo.ErrNoDocuments) {
				http.Error(w, `{"error":"missing or invalid token"}`, http.StatusUnauthorized)
				return
			}
			if err != nil {
				http.Error(w, `{"error":"session validation failed"}`, http.StatusServiceUnavailable)
				return
			}
		}

		user := SessionUser{
			UserID:       claims.Subject,
			Capabilities: claims.Capabilities,
		}
		ctx := context.WithValue(r.Context(), UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
