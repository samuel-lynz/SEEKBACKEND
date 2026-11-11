package repositories

import (
	"context"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/auth/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AuthRepository struct {
	db *mongo.Database
}

func NewAuthRepository(db *mongo.Database) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) InsertUser(ctx context.Context, user models.User) error {
	_, err := r.db.Collection("users").InsertOne(ctx, user)
	return err
}

func (r *AuthRepository) FindUserByEmail(ctx context.Context, email string) (models.User, error) {
	var user models.User
	err := r.db.Collection("users").FindOne(ctx, bson.M{"email": email}).Decode(&user)
	return user, err
}

func (r *AuthRepository) FindUserByID(ctx context.Context, userID string) (models.User, error) {
	var user models.User
	err := r.db.Collection("users").FindOne(ctx, bson.M{"_id": userID}).Decode(&user)
	return user, err
}

func (r *AuthRepository) InsertSession(ctx context.Context, session models.AuthSession) error {
	_, err := r.db.Collection("auth_sessions").InsertOne(ctx, session)
	return err
}

func (r *AuthRepository) FindActiveSession(ctx context.Context, tokenHash string, now time.Time) (models.AuthSession, error) {
	var session models.AuthSession
	err := r.db.Collection("auth_sessions").FindOne(ctx, bson.M{
		"token_hash": tokenHash,
		"expires_at": bson.M{"$gt": now},
	}).Decode(&session)
	return session, err
}

func (r *AuthRepository) UpdateSessionTokenHash(ctx context.Context, sessionID string, oldTokenHash string, newTokenHash string, newExpiresAt time.Time, now time.Time) (int64, error) {
	result, err := r.db.Collection("auth_sessions").UpdateOne(ctx,
		bson.M{"_id": sessionID, "token_hash": oldTokenHash, "expires_at": bson.M{"$gt": now}},
		bson.M{"$set": bson.M{
			"token_hash": newTokenHash,
			"expires_at": newExpiresAt,
			"created_at": now,
		}},
	)
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

func (r *AuthRepository) DeleteSession(ctx context.Context, userID string, tokenHash string) error {
	_, err := r.db.Collection("auth_sessions").DeleteOne(ctx, bson.M{
		"user_id":    userID,
		"token_hash": tokenHash,
	})
	return err
}

func (r *AuthRepository) DeleteSessionByID(ctx context.Context, sessionID string) error {
	_, err := r.db.Collection("auth_sessions").DeleteOne(ctx, bson.M{"_id": sessionID})
	return err
}
