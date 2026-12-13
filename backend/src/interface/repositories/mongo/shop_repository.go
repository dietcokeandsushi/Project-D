package mongo

import (
	"context"
	"errors"
	"regexp"
	"sort"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"vehicleassist/src/domain"
)

type geoDocument struct {
	Type        string    `bson:"type"`
	Coordinates []float64 `bson:"coordinates"`
}

type addressDocument struct {
	AddressLine string      `bson:"address_line"`
	SubDistrict string      `bson:"sub_district"`
	District    string      `bson:"district"`
	Province    string      `bson:"province"`
	Location    geoDocument `bson:"location"`
}

type shopDocument struct {
	ID            primitive.ObjectID `bson:"_id,omitempty"`
	OwnerID       primitive.ObjectID `bson:"owner_id"`
	Name          string             `bson:"name"`
	Description   string             `bson:"description"`
	Phone         string             `bson:"phone"`
	Address       addressDocument    `bson:"address"`
	Services      []string           `bson:"services"`
	IsOpen        bool               `bson:"is_open"`
	QueueStatus   string             `bson:"queue_status"`
	RatingAverage float64            `bson:"rating_average"`
	RatingCount   int                `bson:"rating_count"`
	IsVerified    bool               `bson:"is_verified"`
	CreatedAt     time.Time          `bson:"created_at"`
	UpdatedAt     time.Time          `bson:"updated_at"`
}

type shopRepository struct {
	collection *mongo.Collection
}

// NewShopRepository builds the MongoDB shop repository.
func NewShopRepository(db *mongo.Database) domain.ShopRepository {
	return &shopRepository{collection: db.Collection("shops")}
}

// NewShopRatingStore returns the writer of the rating summary that comes from
// the reviews. It works on the same shops collection.
func NewShopRatingStore(db *mongo.Database) domain.ShopRatingStore {
	return &shopRepository{collection: db.Collection("shops")}
}

// SetRating writes the rating summary of one shop.
func (r *shopRepository) SetRating(ctx context.Context, shopID string, average float64, count int) error {
	objectID, err := primitive.ObjectIDFromHex(shopID)
	if err != nil {
		return domain.ErrNotFound
	}

	update := bson.M{"$set": bson.M{"rating_average": average, "rating_count": count}}
	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *shopRepository) Create(ctx context.Context, shop *domain.Shop) error {
	document, err := toShopDocument(shop)
	if err != nil {
		return err
	}
	document.ID = primitive.NewObjectID()

	_, err = r.collection.InsertOne(ctx, document)
	if err != nil {
		return err
	}
	shop.ID = document.ID.Hex()
	return nil
}

func (r *shopRepository) FindByID(ctx context.Context, id string) (*domain.Shop, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document shopDocument
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toShopEntity(document), nil
}

func (r *shopRepository) FindByOwner(ctx context.Context, ownerID string) (*domain.Shop, error) {
	objectID, err := primitive.ObjectIDFromHex(ownerID)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document shopDocument
	err = r.collection.FindOne(ctx, bson.M{"owner_id": objectID}).Decode(&document)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toShopEntity(document), nil
}

func (r *shopRepository) List(ctx context.Context, filter domain.ShopFilter, page int64, pageSize int64) ([]domain.Shop, int64, error) {
	query := bson.M{}

	if filter.Query != "" {
		query["name"] = bson.M{"$regex": regexp.QuoteMeta(filter.Query), "$options": "i"}
	}
	if filter.Province != "" {
		query["address.province"] = filter.Province
	}
	if filter.IsOpen != nil {
		query["is_open"] = *filter.IsOpen
	}
	if filter.QueueStatus != "" {
		query["queue_status"] = filter.QueueStatus
	}

	total, err := r.collection.CountDocuments(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	findOptions := options.Find().
		SetSort(bson.D{{Key: "rating_average", Value: -1}, {Key: "created_at", Value: -1}}).
		SetSkip((page - 1) * pageSize).
		SetLimit(pageSize)

	cursor, err := r.collection.Find(ctx, query, findOptions)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	shops := []domain.Shop{}
	for cursor.Next(ctx) {
		var document shopDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, 0, err
		}
		shops = append(shops, *toShopEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}
	return shops, total, nil
}

// DistinctProvinces returns the shop provinces without duplicates, sorted.
func (r *shopRepository) DistinctProvinces(ctx context.Context) ([]string, error) {
	values, err := r.collection.Distinct(ctx, "address.province", bson.M{})
	if err != nil {
		return nil, err
	}

	provinces := []string{}
	for _, value := range values {
		province, ok := value.(string)
		if !ok || province == "" {
			continue
		}
		provinces = append(provinces, province)
	}
	sort.Strings(provinces)
	return provinces, nil
}

func (r *shopRepository) Update(ctx context.Context, shop *domain.Shop) error {
	document, err := toShopDocument(shop)
	if err != nil {
		return err
	}

	update := bson.M{"$set": bson.M{
		"name":         document.Name,
		"description":  document.Description,
		"phone":        document.Phone,
		"address":      document.Address,
		"services":     document.Services,
		"is_open":      document.IsOpen,
		"queue_status": document.QueueStatus,
		"updated_at":   document.UpdatedAt,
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

func toShopDocument(shop *domain.Shop) (shopDocument, error) {
	ownerID, err := primitive.ObjectIDFromHex(shop.OwnerID)
	if err != nil {
		return shopDocument{}, domain.ErrNotFound
	}

	document := shopDocument{
		OwnerID:     ownerID,
		Name:        shop.Name,
		Description: shop.Description,
		Phone:       shop.Phone,
		Address: addressDocument{
			AddressLine: shop.AddressLine,
			SubDistrict: shop.SubDistrict,
			District:    shop.District,
			Province:    shop.Province,
			Location: geoDocument{
				Type:        "Point",
				Coordinates: []float64{shop.Location.Longitude, shop.Location.Latitude},
			},
		},
		Services:      shop.Services,
		IsOpen:        shop.IsOpen,
		QueueStatus:   string(shop.QueueStatus),
		RatingAverage: shop.RatingAverage,
		RatingCount:   shop.RatingCount,
		IsVerified:    shop.IsVerified,
		CreatedAt:     shop.CreatedAt,
		UpdatedAt:     shop.UpdatedAt,
	}
	if document.Services == nil {
		document.Services = []string{}
	}
	if shop.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(shop.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document, nil
}

func toShopEntity(document shopDocument) *domain.Shop {
	location := domain.GeoPoint{}
	if len(document.Address.Location.Coordinates) == 2 {
		location.Longitude = document.Address.Location.Coordinates[0]
		location.Latitude = document.Address.Location.Coordinates[1]
	}

	services := document.Services
	if services == nil {
		services = []string{}
	}

	return &domain.Shop{
		ID:            document.ID.Hex(),
		OwnerID:       document.OwnerID.Hex(),
		Name:          document.Name,
		Description:   document.Description,
		Phone:         document.Phone,
		AddressLine:   document.Address.AddressLine,
		SubDistrict:   document.Address.SubDistrict,
		District:      document.Address.District,
		Province:      document.Address.Province,
		Location:      location,
		Services:      services,
		IsOpen:        document.IsOpen,
		QueueStatus:   domain.QueueStatus(document.QueueStatus),
		RatingAverage: document.RatingAverage,
		RatingCount:   document.RatingCount,
		IsVerified:    document.IsVerified,
		CreatedAt:     document.CreatedAt,
		UpdatedAt:     document.UpdatedAt,
	}
}
