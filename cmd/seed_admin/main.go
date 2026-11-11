package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           string    `bson:"_id"`
	Email        string    `bson:"email"`
	PasswordHash string    `bson:"password_hash"`
	Capabilities []string  `bson:"capabilities"`
	CreatedAt    time.Time `bson:"created_at"`
}

func main() {
	adminEmail := os.Getenv("ADMIN_EMAIL")
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	mongoURI := os.Getenv("MONGODB_URI")
	dbName := os.Getenv("MONGO_DB_NAME")
	if dbName == "" {
		dbName = "seek_db" // Match your main server database name
	}

	if adminEmail == "" || adminPassword == "" || mongoURI == "" {
		log.Fatal("Error: ADMIN_EMAIL, ADMIN_PASSWORD, and MONGODB_URI environment variables must be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer client.Disconnect(ctx)

	db := client.Database(dbName)
	usersCollection := db.Collection("users")

	// Check if admin already exists safely
	var existing User
	err = usersCollection.FindOne(ctx, bson.M{"email": adminEmail}).Decode(&existing)
	if err == nil {
		log.Fatalf("Admin user with email %s already exists", adminEmail)
	} else if !errors.Is(err, mongo.ErrNoDocuments) {
		log.Fatalf("Failed to query users collection: %v", err)
	}

	// Hash the password securely using bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(adminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Construct the super-admin user object with unique ObjectID suffix
	adminUser := User{
		ID:           "admin_" + primitive.NewObjectID().Hex(),
		Email:        adminEmail,
		PasswordHash: string(hashedPassword),
		Capabilities: []string{"admin:super", "vendor:verify", "product:moderate", "reconciliation:resolve"},
		CreatedAt:    time.Now().UTC(),
	}

	_, err = usersCollection.InsertOne(ctx, adminUser)
	if err != nil {
		log.Fatalf("Failed to insert admin user: %v", err)
	}

	fmt.Printf("Successfully created super-admin account for %s\n", adminEmail)
}
