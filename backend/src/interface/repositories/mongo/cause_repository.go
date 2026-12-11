package mongo

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"vehicleassist/src/domain"
)

type causeDocument struct {
	ID           primitive.ObjectID   `bson:"_id,omitempty"`
	SymptomIDs   []primitive.ObjectID `bson:"symptom_ids"`
	Title        string               `bson:"title"`
	Description  string               `bson:"description"`
	Severity     string               `bson:"severity"`
	ServiceCodes []string             `bson:"service_codes"`
	CreatedAt    time.Time            `bson:"created_at"`
	UpdatedAt    time.Time            `bson:"updated_at"`
}

type causeRepository struct {
	collection *mongo.Collection
}

// NewCauseRepository builds the MongoDB cause repository.
func NewCauseRepository(db *mongo.Database) domain.CauseRepository {
	return &causeRepository{collection: db.Collection("causes")}
}

func (r *causeRepository) Create(ctx context.Context, cause *domain.Cause) error {
	document := toCauseDocument(cause)
	document.ID = primitive.NewObjectID()

	_, err := r.collection.InsertOne(ctx, document)
	if err != nil {
		return err
	}
	cause.ID = document.ID.Hex()
	return nil
}

func (r *causeRepository) Update(ctx context.Context, cause *domain.Cause) error {
	objectID, err := primitive.ObjectIDFromHex(cause.ID)
	if err != nil {
		return domain.ErrNotFound
	}

	document := toCauseDocument(cause)
	update := bson.M{"$set": bson.M{
		"symptom_ids":   document.SymptomIDs,
		"title":         document.Title,
		"description":   document.Description,
		"severity":      document.Severity,
		"service_codes": document.ServiceCodes,
		"updated_at":    document.UpdatedAt,
	}}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *causeRepository) FindByID(ctx context.Context, id string) (*domain.Cause, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document causeDocument
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toCauseEntity(document), nil
}

func (r *causeRepository) FindBySymptomIDs(ctx context.Context, symptomIDs []string) ([]domain.Cause, error) {
	objectIDs := toObjectIDs(symptomIDs)
	if len(objectIDs) == 0 {
		return []domain.Cause{}, nil
	}

	query := bson.M{"symptom_ids": bson.M{"$in": objectIDs}}
	findOptions := options.Find().SetSort(bson.D{{Key: "severity", Value: 1}})

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	causes := []domain.Cause{}
	for cursor.Next(ctx) {
		var document causeDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, err
		}
		causes = append(causes, *toCauseEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return causes, nil
}

func toCauseDocument(cause *domain.Cause) causeDocument {
	symptomIDs := toObjectIDs(cause.SymptomIDs)
	serviceCodes := cause.ServiceCodes
	if serviceCodes == nil {
		serviceCodes = []string{}
	}

	document := causeDocument{
		SymptomIDs:   symptomIDs,
		Title:        cause.Title,
		Description:  cause.Description,
		Severity:     string(cause.Severity),
		ServiceCodes: serviceCodes,
		CreatedAt:    cause.CreatedAt,
		UpdatedAt:    cause.UpdatedAt,
	}
	if cause.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(cause.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document
}

func toCauseEntity(document causeDocument) *domain.Cause {
	symptomIDs := []string{}
	for _, objectID := range document.SymptomIDs {
		symptomIDs = append(symptomIDs, objectID.Hex())
	}

	serviceCodes := document.ServiceCodes
	if serviceCodes == nil {
		serviceCodes = []string{}
	}

	return &domain.Cause{
		ID:           document.ID.Hex(),
		SymptomIDs:   symptomIDs,
		Title:        document.Title,
		Description:  document.Description,
		Severity:     domain.Severity(document.Severity),
		ServiceCodes: serviceCodes,
		CreatedAt:    document.CreatedAt,
		UpdatedAt:    document.UpdatedAt,
	}
}
