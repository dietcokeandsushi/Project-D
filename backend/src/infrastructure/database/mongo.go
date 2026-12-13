package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// DB wraps the MongoDB client and the database name.
type DB struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// Connect opens the MongoDB connection and pings the server.
func Connect(ctx context.Context, uri string, dbName string) (*DB, error) {
	clientOptions := options.Client().ApplyURI(uri).SetServerSelectionTimeout(10 * time.Second)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}
	return &DB{Client: client, Database: client.Database(dbName)}, nil
}

// Ping checks that the database still answers.
func (d *DB) Ping(ctx context.Context) error {
	return d.Client.Ping(ctx, nil)
}

// Close closes the connection.
func (d *DB) Close(ctx context.Context) error {
	return d.Client.Disconnect(ctx)
}

// EnsureIndexes creates the indexes the API needs. It is safe to run many times.
func (d *DB) EnsureIndexes(ctx context.Context) error {
	_, err := d.Database.Collection("users").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("uniq_email"),
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("vehicles").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "owner_id", Value: 1}},
		Options: options.Index().SetName("idx_owner_id"),
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("symptoms").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "code", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("uniq_symptom_code"),
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("services").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "code", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("uniq_service_code"),
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("causes").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "symptom_ids", Value: 1}},
		Options: options.Index().SetName("idx_symptom_ids"),
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("service_requests").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "customer_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_request_customer"),
		},
		{
			Keys:    bson.D{{Key: "shop_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_request_shop"),
		},
		{
			Keys:    bson.D{{Key: "status", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_request_status"),
		},
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("service_quotes").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "request_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_quote_request"),
		},
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("shop_reviews").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "request_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("uniq_review_request"),
		},
		{
			Keys:    bson.D{{Key: "shop_id", Value: 1}, {Key: "created_at", Value: -1}},
			Options: options.Index().SetName("idx_review_shop"),
		},
	})
	if err != nil {
		return err
	}

	_, err = d.Database.Collection("shops").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys:    bson.D{{Key: "address.location", Value: "2dsphere"}},
			Options: options.Index().SetName("geo_location"),
		},
		{
			Keys:    bson.D{{Key: "owner_id", Value: 1}},
			Options: options.Index().SetName("idx_shop_owner_id"),
		},
	})
	return err
}
