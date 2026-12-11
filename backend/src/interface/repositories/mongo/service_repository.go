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

type serviceDocument struct {
	ID              primitive.ObjectID `bson:"_id,omitempty"`
	Code            string             `bson:"code"`
	Name            string             `bson:"name"`
	Description     string             `bson:"description"`
	Category        string             `bson:"category"`
	VehicleTypes    []string           `bson:"vehicle_types"`
	PriceMin        int                `bson:"price_min"`
	PriceMax        int                `bson:"price_max"`
	DurationMinutes int                `bson:"duration_minutes"`
	IsActive        bool               `bson:"is_active"`
	CreatedAt       time.Time          `bson:"created_at"`
	UpdatedAt       time.Time          `bson:"updated_at"`
}

type serviceRepository struct {
	collection *mongo.Collection
}

// NewServiceRepository builds the MongoDB service price repository.
func NewServiceRepository(db *mongo.Database) domain.ServiceRepository {
	return &serviceRepository{collection: db.Collection("services")}
}

func (r *serviceRepository) Create(ctx context.Context, service *domain.Service) error {
	document := toServiceDocument(service)
	document.ID = primitive.NewObjectID()

	_, err := r.collection.InsertOne(ctx, document)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrCodeTaken
		}
		return err
	}
	service.ID = document.ID.Hex()
	return nil
}

func (r *serviceRepository) Update(ctx context.Context, service *domain.Service) error {
	objectID, err := primitive.ObjectIDFromHex(service.ID)
	if err != nil {
		return domain.ErrNotFound
	}

	document := toServiceDocument(service)
	update := bson.M{"$set": bson.M{
		"code":             document.Code,
		"name":             document.Name,
		"description":      document.Description,
		"category":         document.Category,
		"vehicle_types":    document.VehicleTypes,
		"price_min":        document.PriceMin,
		"price_max":        document.PriceMax,
		"duration_minutes": document.DurationMinutes,
		"is_active":        document.IsActive,
		"updated_at":       document.UpdatedAt,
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

func (r *serviceRepository) FindByID(ctx context.Context, id string) (*domain.Service, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document serviceDocument
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toServiceEntity(document), nil
}

func (r *serviceRepository) FindByCodes(ctx context.Context, codes []string) ([]domain.Service, error) {
	if len(codes) == 0 {
		return []domain.Service{}, nil
	}

	cursor, err := r.collection.Find(ctx, bson.M{"code": bson.M{"$in": codes}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	services := []domain.Service{}
	for cursor.Next(ctx) {
		var document serviceDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, err
		}
		services = append(services, *toServiceEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return services, nil
}

func (r *serviceRepository) List(ctx context.Context, filter domain.ServiceFilter, page int64, pageSize int64) ([]domain.Service, int64, error) {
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
		query["name"] = bson.M{"$regex": regexp.QuoteMeta(filter.Query), "$options": "i"}
	}

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "category", Value: 1}, {Key: "name", Value: 1}}).
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize)

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	services := []domain.Service{}
	for cursor.Next(ctx) {
		var document serviceDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, 0, err
		}
		services = append(services, *toServiceEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}
	return services, total, nil
}

func toServiceDocument(service *domain.Service) serviceDocument {
	vehicleTypes := []string{}
	for _, vehicleType := range service.VehicleTypes {
		vehicleTypes = append(vehicleTypes, string(vehicleType))
	}

	document := serviceDocument{
		Code:            service.Code,
		Name:            service.Name,
		Description:     service.Description,
		Category:        service.Category,
		VehicleTypes:    vehicleTypes,
		PriceMin:        service.PriceMin,
		PriceMax:        service.PriceMax,
		DurationMinutes: service.DurationMinutes,
		IsActive:        service.IsActive,
		CreatedAt:       service.CreatedAt,
		UpdatedAt:       service.UpdatedAt,
	}
	if service.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(service.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document
}

func toServiceEntity(document serviceDocument) *domain.Service {
	vehicleTypes := []domain.VehicleType{}
	for _, vehicleType := range document.VehicleTypes {
		vehicleTypes = append(vehicleTypes, domain.VehicleType(vehicleType))
	}

	return &domain.Service{
		ID:              document.ID.Hex(),
		Code:            document.Code,
		Name:            document.Name,
		Description:     document.Description,
		Category:        document.Category,
		VehicleTypes:    vehicleTypes,
		PriceMin:        document.PriceMin,
		PriceMax:        document.PriceMax,
		DurationMinutes: document.DurationMinutes,
		IsActive:        document.IsActive,
		CreatedAt:       document.CreatedAt,
		UpdatedAt:       document.UpdatedAt,
	}
}
