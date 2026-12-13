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

type requestEventDocument struct {
	Status  string    `bson:"status"`
	Note    string    `bson:"note"`
	ActorID string    `bson:"actor_id"`
	At      time.Time `bson:"at"`
}

type requestImageDocument struct {
	ID         string    `bson:"id"`
	FileName   string    `bson:"file_name"`
	UploadedBy string    `bson:"uploaded_by"`
	At         time.Time `bson:"at"`
}

type serviceRequestDocument struct {
	ID               primitive.ObjectID     `bson:"_id,omitempty"`
	CustomerID       primitive.ObjectID     `bson:"customer_id"`
	VehicleID        primitive.ObjectID     `bson:"vehicle_id,omitempty"`
	VehicleType      string                 `bson:"vehicle_type"`
	ContactPhone     string                 `bson:"contact_phone"`
	Province         string                 `bson:"province"`
	AddressLine      string                 `bson:"address_line"`
	Location         geoDocument            `bson:"location"`
	HasLocation      bool                   `bson:"has_location"`
	IssueDescription string                 `bson:"issue_description"`
	SymptomIDs       []string               `bson:"symptom_ids"`
	ServiceCodes     []string               `bson:"service_codes"`
	Status           string                 `bson:"status"`
	ShopID           primitive.ObjectID     `bson:"shop_id,omitempty"`
	CancelReason     string                 `bson:"cancel_reason"`
	History          []requestEventDocument `bson:"history"`
	Images           []requestImageDocument `bson:"images"`
	CreatedAt        time.Time              `bson:"created_at"`
	UpdatedAt        time.Time              `bson:"updated_at"`
}

type serviceRequestRepository struct {
	collection *mongo.Collection
}

// NewServiceRequestRepository builds the MongoDB service request repository.
func NewServiceRequestRepository(db *mongo.Database) domain.ServiceRequestRepository {
	return &serviceRequestRepository{collection: db.Collection("service_requests")}
}

func (r *serviceRequestRepository) Create(ctx context.Context, request *domain.ServiceRequest) error {
	document, err := toServiceRequestDocument(request)
	if err != nil {
		return err
	}
	document.ID = primitive.NewObjectID()

	if _, err := r.collection.InsertOne(ctx, document); err != nil {
		return err
	}
	request.ID = document.ID.Hex()
	return nil
}

func (r *serviceRequestRepository) FindByID(ctx context.Context, id string) (*domain.ServiceRequest, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document serviceRequestDocument
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toServiceRequestEntity(document), nil
}

func (r *serviceRequestRepository) Update(ctx context.Context, request *domain.ServiceRequest) error {
	document, err := toServiceRequestDocument(request)
	if err != nil {
		return err
	}

	update := bson.M{"$set": bson.M{
		"status":        document.Status,
		"shop_id":       document.ShopID,
		"cancel_reason": document.CancelReason,
		"history":       document.History,
		"images":        document.Images,
		"updated_at":    document.UpdatedAt,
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

// Accept takes a pending request in one atomic update.
// The filter includes status=pending, so only one shop can win.
func (r *serviceRequestRepository) Accept(ctx context.Context, id string, shopID string, event domain.ServiceRequestEvent) (*domain.ServiceRequest, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	shopObjectID, err := primitive.ObjectIDFromHex(shopID)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	filter := bson.M{
		"_id":    objectID,
		"status": string(domain.RequestPending),
	}
	update := bson.M{
		"$set": bson.M{
			"status":     string(domain.RequestAccepted),
			"shop_id":    shopObjectID,
			"updated_at": event.At,
		},
		"$push": bson.M{"history": requestEventDocument{
			Status:  string(event.Status),
			Note:    event.Note,
			ActorID: event.ActorID,
			At:      event.At,
		}},
	}

	var document serviceRequestDocument
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	if err := r.collection.FindOneAndUpdate(ctx, filter, update, opts).Decode(&document); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return r.alreadyTaken(ctx, objectID)
		}
		return nil, err
	}
	return toServiceRequestEntity(document), nil
}

// alreadyTaken decides why an accept did not match: not found, or another shop won.
func (r *serviceRequestRepository) alreadyTaken(ctx context.Context, objectID primitive.ObjectID) (*domain.ServiceRequest, error) {
	var document serviceRequestDocument
	err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return nil, domain.ErrAlreadyTaken
}

func (r *serviceRequestRepository) List(ctx context.Context, filter domain.ServiceRequestFilter, page int64, pageSize int64) ([]domain.ServiceRequest, int64, error) {
	query := bson.M{}

	if filter.CustomerID != "" {
		customerID, err := primitive.ObjectIDFromHex(filter.CustomerID)
		if err != nil {
			return nil, 0, domain.ErrNotFound
		}
		query["customer_id"] = customerID
	}
	if filter.ShopID != "" {
		shopID, err := primitive.ObjectIDFromHex(filter.ShopID)
		if err != nil {
			return nil, 0, domain.ErrNotFound
		}
		query["shop_id"] = shopID
	}
	if filter.VehicleID != "" {
		vehicleID, err := primitive.ObjectIDFromHex(filter.VehicleID)
		if err != nil {
			return nil, 0, domain.ErrNotFound
		}
		query["vehicle_id"] = vehicleID
	}
	if filter.Status != "" {
		query["status"] = filter.Status
	}
	if filter.Province != "" {
		query["province"] = filter.Province
	}

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "created_at", Value: -1}}).
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize)

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	requests := []domain.ServiceRequest{}
	for cursor.Next(ctx) {
		var document serviceRequestDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, 0, err
		}
		requests = append(requests, *toServiceRequestEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}
	return requests, total, nil
}

func toServiceRequestDocument(request *domain.ServiceRequest) (serviceRequestDocument, error) {
	customerID, err := primitive.ObjectIDFromHex(request.CustomerID)
	if err != nil {
		return serviceRequestDocument{}, domain.ErrNotFound
	}

	document := serviceRequestDocument{
		CustomerID:       customerID,
		VehicleType:      string(request.VehicleType),
		ContactPhone:     request.ContactPhone,
		Province:         request.Province,
		AddressLine:      request.AddressLine,
		HasLocation:      request.HasLocation,
		IssueDescription: request.IssueDescription,
		SymptomIDs:       request.SymptomIDs,
		ServiceCodes:     request.ServiceCodes,
		Status:           string(request.Status),
		CancelReason:     request.CancelReason,
		History:          toRequestEventDocuments(request.History),
		Images:           toRequestImageDocuments(request.Images),
		CreatedAt:        request.CreatedAt,
		UpdatedAt:        request.UpdatedAt,
	}

	if request.VehicleID != "" {
		vehicleID, err := primitive.ObjectIDFromHex(request.VehicleID)
		if err != nil {
			return serviceRequestDocument{}, domain.ErrNotFound
		}
		document.VehicleID = vehicleID
	}
	if request.ShopID != "" {
		shopID, err := primitive.ObjectIDFromHex(request.ShopID)
		if err != nil {
			return serviceRequestDocument{}, domain.ErrNotFound
		}
		document.ShopID = shopID
	}
	if request.HasLocation {
		document.Location = geoDocument{
			Type:        "Point",
			Coordinates: []float64{request.Location.Longitude, request.Location.Latitude},
		}
	}
	if request.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(request.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document, nil
}

func toRequestEventDocuments(events []domain.ServiceRequestEvent) []requestEventDocument {
	result := []requestEventDocument{}
	for _, event := range events {
		result = append(result, requestEventDocument{
			Status:  string(event.Status),
			Note:    event.Note,
			ActorID: event.ActorID,
			At:      event.At,
		})
	}
	return result
}

func toRequestImageDocuments(images []domain.ServiceRequestImage) []requestImageDocument {
	result := []requestImageDocument{}
	for _, image := range images {
		result = append(result, requestImageDocument{
			ID:         image.ID,
			FileName:   image.FileName,
			UploadedBy: image.UploadedBy,
			At:         image.At,
		})
	}
	return result
}

func toServiceRequestEntity(document serviceRequestDocument) *domain.ServiceRequest {
	request := &domain.ServiceRequest{
		ID:               document.ID.Hex(),
		CustomerID:       document.CustomerID.Hex(),
		VehicleType:      domain.VehicleType(document.VehicleType),
		ContactPhone:     document.ContactPhone,
		Province:         document.Province,
		AddressLine:      document.AddressLine,
		HasLocation:      document.HasLocation,
		IssueDescription: document.IssueDescription,
		SymptomIDs:       document.SymptomIDs,
		ServiceCodes:     document.ServiceCodes,
		Status:           domain.ServiceRequestStatus(document.Status),
		CancelReason:     document.CancelReason,
		CreatedAt:        document.CreatedAt,
		UpdatedAt:        document.UpdatedAt,
	}

	if !document.VehicleID.IsZero() {
		request.VehicleID = document.VehicleID.Hex()
	}
	if !document.ShopID.IsZero() {
		request.ShopID = document.ShopID.Hex()
	}
	if document.HasLocation && len(document.Location.Coordinates) == 2 {
		request.Location = domain.GeoPoint{
			Longitude: document.Location.Coordinates[0],
			Latitude:  document.Location.Coordinates[1],
		}
	}
	for _, event := range document.History {
		request.History = append(request.History, domain.ServiceRequestEvent{
			Status:  domain.ServiceRequestStatus(event.Status),
			Note:    event.Note,
			ActorID: event.ActorID,
			At:      event.At,
		})
	}
	if request.History == nil {
		request.History = []domain.ServiceRequestEvent{}
	}
	for _, image := range document.Images {
		request.Images = append(request.Images, domain.ServiceRequestImage{
			ID:         image.ID,
			FileName:   image.FileName,
			UploadedBy: image.UploadedBy,
			At:         image.At,
		})
	}
	if request.Images == nil {
		request.Images = []domain.ServiceRequestImage{}
	}
	return request
}
