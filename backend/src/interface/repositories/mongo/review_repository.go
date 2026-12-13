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

type reviewDocument struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	ShopID       primitive.ObjectID `bson:"shop_id"`
	RequestID    primitive.ObjectID `bson:"request_id"`
	CustomerID   primitive.ObjectID `bson:"customer_id"`
	CustomerName string             `bson:"customer_name"`
	Rating       int                `bson:"rating"`
	Comment      string             `bson:"comment"`
	CreatedAt    time.Time          `bson:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at"`
}

type reviewRepository struct {
	collection *mongo.Collection
	shops      *mongo.Collection
}

// NewReviewRepository builds the MongoDB shop review repository.
func NewReviewRepository(db *mongo.Database) domain.ReviewRepository {
	return &reviewRepository{
		collection: db.Collection("shop_reviews"),
		shops:      db.Collection("shops"),
	}
}

func (r *reviewRepository) Create(ctx context.Context, review *domain.ShopReview) error {
	document, err := toReviewDocument(review)
	if err != nil {
		return err
	}
	document.ID = primitive.NewObjectID()

	if _, err := r.collection.InsertOne(ctx, document); err != nil {
		// The unique index on request_id keeps one review per request,
		// even when two requests arrive at the same time.
		if mongo.IsDuplicateKeyError(err) {
			return domain.ErrReviewTaken
		}
		return err
	}
	review.ID = document.ID.Hex()
	return nil
}

func (r *reviewRepository) FindByRequest(ctx context.Context, requestID string) (*domain.ShopReview, error) {
	objectID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document reviewDocument
	if err := r.collection.FindOne(ctx, bson.M{"request_id": objectID}).Decode(&document); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toReviewEntity(document), nil
}

func (r *reviewRepository) ListByShop(ctx context.Context, shopID string, page int64, pageSize int64) ([]domain.ShopReview, int64, error) {
	objectID, err := primitive.ObjectIDFromHex(shopID)
	if err != nil {
		return nil, 0, domain.ErrNotFound
	}

	query := bson.M{"shop_id": objectID}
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

	reviews := []domain.ShopReview{}
	for cursor.Next(ctx) {
		var document reviewDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, 0, err
		}
		reviews = append(reviews, *toReviewEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, 0, err
	}
	return reviews, total, nil
}

func (r *reviewRepository) Summary(ctx context.Context, shopID string) (float64, int, error) {
	objectID, err := primitive.ObjectIDFromHex(shopID)
	if err != nil {
		return 0, 0, domain.ErrNotFound
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: bson.M{"shop_id": objectID}}},
		{{Key: "$group", Value: bson.M{
			"_id":     nil,
			"average": bson.M{"$avg": "$rating"},
			"count":   bson.M{"$sum": 1},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return 0, 0, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Average float64 `bson:"average"`
		Count   int     `bson:"count"`
	}
	if !cursor.Next(ctx) {
		if err := cursor.Err(); err != nil {
			return 0, 0, err
		}
		return 0, 0, nil
	}
	if err := cursor.Decode(&result); err != nil {
		return 0, 0, err
	}
	return result.Average, result.Count, nil
}

func toReviewDocument(review *domain.ShopReview) (reviewDocument, error) {
	shopID, err := primitive.ObjectIDFromHex(review.ShopID)
	if err != nil {
		return reviewDocument{}, domain.ErrNotFound
	}
	requestID, err := primitive.ObjectIDFromHex(review.RequestID)
	if err != nil {
		return reviewDocument{}, domain.ErrNotFound
	}
	customerID, err := primitive.ObjectIDFromHex(review.CustomerID)
	if err != nil {
		return reviewDocument{}, domain.ErrNotFound
	}

	return reviewDocument{
		ShopID:       shopID,
		RequestID:    requestID,
		CustomerID:   customerID,
		CustomerName: review.CustomerName,
		Rating:       review.Rating,
		Comment:      review.Comment,
		CreatedAt:    review.CreatedAt,
		UpdatedAt:    review.UpdatedAt,
	}, nil
}

func toReviewEntity(document reviewDocument) *domain.ShopReview {
	return &domain.ShopReview{
		ID:           document.ID.Hex(),
		ShopID:       document.ShopID.Hex(),
		RequestID:    document.RequestID.Hex(),
		CustomerID:   document.CustomerID.Hex(),
		CustomerName: document.CustomerName,
		Rating:       document.Rating,
		Comment:      document.Comment,
		CreatedAt:    document.CreatedAt,
		UpdatedAt:    document.UpdatedAt,
	}
}
