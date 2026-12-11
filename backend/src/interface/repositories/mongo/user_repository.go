package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"vehicleassist/src/domain"
)

type userDocument struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Email        string             `bson:"email"`
	PasswordHash string             `bson:"password_hash"`
	FullName     string             `bson:"full_name"`
	Phone        string             `bson:"phone"`
	Role         string             `bson:"role"`
	ShopID       string             `bson:"shop_id,omitempty"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
}

type userRepository struct {
	collection *mongo.Collection
}

// NewUserRepository builds the MongoDB user repository.
func NewUserRepository(db *mongo.Database) domain.UserRepository {
	return &userRepository{collection: db.Collection("users")}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	document := toUserDocument(user)
	document.ID = primitive.NewObjectID()

	result, err := r.collection.InsertOne(ctx, document)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrEmailTaken
		}
		return err
	}

	id, _ := result.InsertedID.(primitive.ObjectID)
	user.ID = id.Hex()
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	return r.findOne(ctx, bson.M{"_id": objectID})
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.findOne(ctx, bson.M{"email": email})
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	objectID, err := primitive.ObjectIDFromHex(user.ID)
	if err != nil {
		return domain.ErrNotFound
	}

	update := bson.M{
		"$set": bson.M{
			"full_name":  user.FullName,
			"phone":      user.Phone,
			"role":       string(user.Role),
			"shop_id":    user.ShopID,
			"updated_at": time.Now().UTC(),
		},
	}
	_, err = r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	return err
}

func (r *userRepository) findOne(ctx context.Context, filter bson.M) (*domain.User, error) {
	var document userDocument
	err := r.collection.FindOne(ctx, filter).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toUserEntity(document), nil
}

func toUserDocument(user *domain.User) userDocument {
	document := userDocument{
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		FullName:     user.FullName,
		Phone:        user.Phone,
		Role:         string(user.Role),
		ShopID:       user.ShopID,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
	if user.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(user.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document
}

func toUserEntity(document userDocument) *domain.User {
	return &domain.User{
		ID:           document.ID.Hex(),
		Email:        document.Email,
		PasswordHash: document.PasswordHash,
		FullName:     document.FullName,
		Phone:        document.Phone,
		Role:         domain.Role(document.Role),
		ShopID:       document.ShopID,
		CreatedAt:    document.CreatedAt,
		UpdatedAt:    document.UpdatedAt,
	}
}
