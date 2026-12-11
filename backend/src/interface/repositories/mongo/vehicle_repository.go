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

type vehicleDocument struct {
	ID             primitive.ObjectID `bson:"_id,omitempty"`
	OwnerID        primitive.ObjectID `bson:"owner_id"`
	VehicleType    string             `bson:"vehicle_type"`
	Brand          string             `bson:"brand"`
	Model          string             `bson:"model"`
	Year           int                `bson:"year"`
	PlateNumber    string             `bson:"plate_number"`
	CurrentMileage int                `bson:"current_mileage"`
	CreatedAt      time.Time          `bson:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at"`
}

type vehicleRepository struct {
	collection *mongo.Collection
}

// NewVehicleRepository builds the MongoDB vehicle repository.
func NewVehicleRepository(db *mongo.Database) domain.VehicleRepository {
	return &vehicleRepository{collection: db.Collection("vehicles")}
}

func (r *vehicleRepository) Create(ctx context.Context, vehicle *domain.Vehicle) error {
	document, err := toVehicleDocument(vehicle)
	if err != nil {
		return err
	}
	document.ID = primitive.NewObjectID()

	_, err = r.collection.InsertOne(ctx, document)
	if err != nil {
		return err
	}
	vehicle.ID = document.ID.Hex()
	return nil
}

func (r *vehicleRepository) FindByID(ctx context.Context, id string) (*domain.Vehicle, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document vehicleDocument
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toVehicleEntity(document), nil
}

func (r *vehicleRepository) ListByOwner(ctx context.Context, ownerID string, page int64, pageSize int64) ([]domain.Vehicle, int64, error) {
	objectID, err := primitive.ObjectIDFromHex(ownerID)
	if err != nil {
		return nil, 0, domain.ErrNotFound
	}

	filter := bson.M{"owner_id": objectID}
	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize)

	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	vehicles := []domain.Vehicle{}
	for cursor.Next(ctx) {
		var document vehicleDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, 0, err
		}
		vehicles = append(vehicles, *toVehicleEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}
	return vehicles, total, nil
}

func (r *vehicleRepository) Update(ctx context.Context, vehicle *domain.Vehicle) error {
	document, err := toVehicleDocument(vehicle)
	if err != nil {
		return err
	}

	update := bson.M{"$set": bson.M{
		"vehicle_type":    document.VehicleType,
		"brand":           document.Brand,
		"model":           document.Model,
		"year":            document.Year,
		"plate_number":    document.PlateNumber,
		"current_mileage": document.CurrentMileage,
		"updated_at":      document.UpdatedAt,
	}}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": document.ID}, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *vehicleRepository) Delete(ctx context.Context, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.ErrNotFound
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func toVehicleDocument(vehicle *domain.Vehicle) (vehicleDocument, error) {
	ownerID, err := primitive.ObjectIDFromHex(vehicle.OwnerID)
	if err != nil {
		return vehicleDocument{}, domain.ErrNotFound
	}

	document := vehicleDocument{
		OwnerID:        ownerID,
		VehicleType:    string(vehicle.VehicleType),
		Brand:          vehicle.Brand,
		Model:          vehicle.Model,
		Year:           vehicle.Year,
		PlateNumber:    vehicle.PlateNumber,
		CurrentMileage: vehicle.CurrentMileage,
		CreatedAt:      vehicle.CreatedAt,
		UpdatedAt:      vehicle.UpdatedAt,
	}
	if vehicle.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(vehicle.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document, nil
}

func toVehicleEntity(document vehicleDocument) *domain.Vehicle {
	return &domain.Vehicle{
		ID:             document.ID.Hex(),
		OwnerID:        document.OwnerID.Hex(),
		VehicleType:    domain.VehicleType(document.VehicleType),
		Brand:          document.Brand,
		Model:          document.Model,
		Year:           document.Year,
		PlateNumber:    document.PlateNumber,
		CurrentMileage: document.CurrentMileage,
		CreatedAt:      document.CreatedAt,
		UpdatedAt:      document.UpdatedAt,
	}
}
