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

type quoteItemDocument struct {
	Name  string `bson:"name"`
	Price int    `bson:"price"`
}

type quoteDocument struct {
	ID         primitive.ObjectID  `bson:"_id,omitempty"`
	RequestID  primitive.ObjectID  `bson:"request_id"`
	ShopID     primitive.ObjectID  `bson:"shop_id"`
	CustomerID primitive.ObjectID  `bson:"customer_id"`
	Items      []quoteItemDocument `bson:"items"`
	Total      int                 `bson:"total"`
	Note       string              `bson:"note"`
	Status     string              `bson:"status"`
	CreatedAt  time.Time           `bson:"created_at"`
	UpdatedAt  time.Time           `bson:"updated_at"`
}

type quoteRepository struct {
	collection *mongo.Collection
}

// NewQuoteRepository builds the MongoDB repair quote repository.
func NewQuoteRepository(db *mongo.Database) domain.QuoteRepository {
	return &quoteRepository{collection: db.Collection("service_quotes")}
}

func (r *quoteRepository) Create(ctx context.Context, quote *domain.ServiceQuote) error {
	document, err := toQuoteDocument(quote)
	if err != nil {
		return err
	}
	document.ID = primitive.NewObjectID()

	if _, err := r.collection.InsertOne(ctx, document); err != nil {
		return err
	}
	quote.ID = document.ID.Hex()
	return nil
}

func (r *quoteRepository) FindByID(ctx context.Context, id string) (*domain.ServiceQuote, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	var document quoteDocument
	if err := r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&document); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	return toQuoteEntity(document), nil
}

func (r *quoteRepository) ListByRequest(ctx context.Context, requestID string) ([]domain.ServiceQuote, error) {
	objectID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return nil, domain.ErrNotFound
	}

	findOptions := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	cursor, err := r.collection.Find(ctx, bson.M{"request_id": objectID}, findOptions)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	quotes := []domain.ServiceQuote{}
	for cursor.Next(ctx) {
		var document quoteDocument
		if err := cursor.Decode(&document); err != nil {
			return nil, err
		}
		quotes = append(quotes, *toQuoteEntity(document))
	}
	if err := cursor.Err(); err != nil {
		return nil, err
	}
	return quotes, nil
}

// Decide only matches a quote that still waits for the customer.
func (r *quoteRepository) Decide(ctx context.Context, id string, status domain.QuoteStatus, at time.Time) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return domain.ErrNotFound
	}

	filter := bson.M{"_id": objectID, "status": string(domain.QuotePending)}
	update := bson.M{"$set": bson.M{"status": string(status), "updated_at": at}}

	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *quoteRepository) RejectPending(ctx context.Context, requestID string, keepID string, at time.Time) error {
	requestObjectID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return domain.ErrNotFound
	}

	filter := bson.M{"request_id": requestObjectID, "status": string(domain.QuotePending)}
	if keepID != "" {
		keepObjectID, err := primitive.ObjectIDFromHex(keepID)
		if err != nil {
			return domain.ErrNotFound
		}
		filter["_id"] = bson.M{"$ne": keepObjectID}
	}

	update := bson.M{"$set": bson.M{"status": string(domain.QuoteRejected), "updated_at": at}}
	_, err = r.collection.UpdateMany(ctx, filter, update)
	return err
}

func toQuoteDocument(quote *domain.ServiceQuote) (quoteDocument, error) {
	requestID, err := primitive.ObjectIDFromHex(quote.RequestID)
	if err != nil {
		return quoteDocument{}, domain.ErrNotFound
	}
	shopID, err := primitive.ObjectIDFromHex(quote.ShopID)
	if err != nil {
		return quoteDocument{}, domain.ErrNotFound
	}
	customerID, err := primitive.ObjectIDFromHex(quote.CustomerID)
	if err != nil {
		return quoteDocument{}, domain.ErrNotFound
	}

	items := []quoteItemDocument{}
	for _, item := range quote.Items {
		items = append(items, quoteItemDocument{Name: item.Name, Price: item.Price})
	}

	document := quoteDocument{
		RequestID:  requestID,
		ShopID:     shopID,
		CustomerID: customerID,
		Items:      items,
		Total:      quote.Total,
		Note:       quote.Note,
		Status:     string(quote.Status),
		CreatedAt:  quote.CreatedAt,
		UpdatedAt:  quote.UpdatedAt,
	}
	if quote.ID != "" {
		objectID, err := primitive.ObjectIDFromHex(quote.ID)
		if err == nil {
			document.ID = objectID
		}
	}
	return document, nil
}

func toQuoteEntity(document quoteDocument) *domain.ServiceQuote {
	quote := &domain.ServiceQuote{
		ID:         document.ID.Hex(),
		RequestID:  document.RequestID.Hex(),
		ShopID:     document.ShopID.Hex(),
		CustomerID: document.CustomerID.Hex(),
		Total:      document.Total,
		Note:       document.Note,
		Status:     domain.QuoteStatus(document.Status),
		CreatedAt:  document.CreatedAt,
		UpdatedAt:  document.UpdatedAt,
	}
	for _, item := range document.Items {
		quote.Items = append(quote.Items, domain.QuoteItem{Name: item.Name, Price: item.Price})
	}
	if quote.Items == nil {
		quote.Items = []domain.QuoteItem{}
	}
	return quote
}
