package mongo

import (
	"context"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"vehicleassist/src/domain"
)

type symptomDocument struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Code         string             `bson:"code"`
	Title        string             `bson:"title"`
	Description  string             `bson:"description"`
	Category     string             `bson:"category"`
	VehicleTypes []string           `bson:"vehicle_types"`
	IsActive     bool               `bson:"is_active"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
}

type symptomRepository struct {
	collection *mongo.Collection
}

// NewSymptomRepository builds the MongoDB symptom repository.
func NewSymptomRepository(db *mongo.Database) domain.SymptomRepository {
	return &symptomRepository{collection: db.Collection("symptoms")}
}

func (r *symptomRepository) Create(ctx context.Context, symptom *domain.Symptom) error {
	document := toSymptomDocument(symptom)
	document.ID = primitive.NewObjectID()

	_, err := r.collection.InsertOne(ctx, document)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrCodeTaken
		}
		return err
	}
	symptom.ID = document.ID.Hex()
	return nil
}

func (r *symptomRepository) Update(ctx context.Context, symptom *domain.Symptom) error {
	objectID, err := primitive.ObjectIDFromHex(symptom.ID)
	if err != nil {
		return domain.ErrNotFound
	}

	document := toSymptomDocument(symptom)
	update := bson.M{"$set": bson.M{
		"code":          document.Code,
		"title":         document.Title,
		"description":   document.Description,
		"category":      document.Category,
		"vehicle_types": document.VehicleTypes,
		"is_active":     document.IsActive,
		"updated_at":    document.UpdatedAt,
	}}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrCodeTaken
		}
		return err
	}
	if result.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *symptomRepository) FindByID(ctx context.Context, id string) (*domain.Symptom, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document symptomDocument
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toSymptomEntity(document), nil
}

func (r *symptomRepository) FindByIDs(ctx context.Context, ids []string) ([]domain.Symptom, error) {
	objectIDs := toObjectIDs(ids)
	if len(objectIDs) == 0 {
		return []domain.Symptom{}, nil
	}

	cursor, err := r.collection.Find(ctx, bson.M{"_id": bson.M{"$in": objectIDs}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	symptoms := []domain.Symptom{}
	for cursor.Next(ctx) {
		var document symptomDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, err
		}
		symptoms = append(symptoms, *toSymptomEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return symptoms, nil
}

func (r *symptomRepository) List(ctx context.Context, filter domain.SymptomFilter, page int64, pageSize int64) ([]domain.Symptom, int64, error) {
	query := bson.M{}

	if !filter.IncludeInactive {
		query["is_active"] = true
	}
	if filter.VehicleType != "" {
		query["vehicle_types"] = filter.VehicleType
	}
	if filter.Category != "" {
		query["category"] = filter.Category
	}
	if filter.Query != "" {
		query["title"] = bson.M{"$regex": regexp.QuoteMeta(filter.Query), "$options": "i"}
	}

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "category", Value: 1}, {Key: "title", Value: 1}}).
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize)

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	symptoms := []domain.Symptom{}
	for cursor.Next(ctx) {
		var document symptomDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, 0, err
		}
		symptoms = append(symptoms, *toSymptomEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}
	return symptoms, total, nil
}

func toSymptomDocument(symptom *domain.Symptom) symptomDocument {
	vehicleTypes := []string{}
	for _, vehicleType := range symptom.VehicleTypes {
		vehicleTypes = append(vehicleTypes, string(vehicleType))
	}

	document := symptomDocument{
		Code:         symptom.Code,
		Title:        symptom.Title,
		Description:  symptom.Description,
		Category:     symptom.Category,
		VehicleTypes: vehicleTypes,
		IsActive:     symptom.IsActive,
		CreatedAt:    symptom.CreatedAt,
		UpdatedAt:    symptom.UpdatedAt,
	}
	if symptom.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(symptom.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document
}

func toSymptomEntity(document symptomDocument) *domain.Symptom {
	vehicleTypes := []domain.VehicleType{}
	for _, vehicleType := range document.VehicleTypes {
		vehicleTypes = append(vehicleTypes, domain.VehicleType(vehicleType))
	}

	return &domain.Symptom{
		ID:           document.ID.Hex(),
		Code:         document.Code,
		Title:        document.Title,
		Description:  document.Description,
		Category:     document.Category,
		VehicleTypes: vehicleTypes,
		IsActive:     document.IsActive,
		CreatedAt:    document.CreatedAt,
		UpdatedAt:    document.UpdatedAt,
	}
}

// toObjectIDs drops strings that are not valid MongoDB IDs.
func toObjectIDs(ids []string) []primitive.ObjectID {
	result := []primitive.ObjectID{}
	for _, id := range ids {
		objectID, err := primitive.ObjectIDFromHex(id)
		if err != nil {
			continue
		}
		result = append(result, objectID)
	}
	return result
}
