package repository

import (
	"alumni/app/models"
	"alumni/database"
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type UserRepository struct{}

// Constructor opsional (kalau mau pakai dependency injection)
func NewUserRepository() *UserRepository {
	return &UserRepository{}
}

// ==========================================================
// GET USER BY USERNAME
// ==========================================================
func (r *UserRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := database.MongoDB.Collection("users").
		FindOne(ctx, bson.M{"username": username}).
		Decode(&user)

	if err != nil {
		// Kalau user tidak ditemukan, return nil agar bisa dicek di service
		return nil, nil
	}

	return &user, nil
}

// ==========================================================
// GET USER BY ID
// ==========================================================
func (r *UserRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, errors.New("ID tidak valid")
	}

	err = database.MongoDB.Collection("users").
		FindOne(ctx, bson.M{"_id": objID}).
		Decode(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// ==========================================================
// CREATE USER
// ==========================================================
func (r *UserRepository) CreateUser(ctx context.Context, user *models.User) (string, error) {
	data := bson.M{
		"username":  user.Username,
		"email":     user.Email,
		"password":  user.Password,
		"role":      user.Role,
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}

	result, err := database.MongoDB.Collection("users").InsertOne(ctx, data)
	if err != nil {
		return "", err
	}

	id := result.InsertedID.(primitive.ObjectID).Hex()
	return id, nil
}
