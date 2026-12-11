package mongo

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"vehicleassist/src/domain"
)

// removeIfPresent deletes a document by id when the id is a valid ObjectID.
func removeIfPresent(ctx context.Context, coll *mongo.Collection, id string) {
	if oid, err := primitive.ObjectIDFromHex(id); err == nil {
		_, _ = coll.DeleteOne(ctx, map[string]any{"_id": oid})
	}
}

func TestAcceptAtomicRealMongo(t *testing.T) {
	uri := os.Getenv("TEST_MONGODB_URI")
	if uri == "" {
		t.Skip("set the test MongoDB URI in this package var or env to run this test")
	}
	ctx := context.Background()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() { _ = client.Disconnect(ctx) }()
	db := client.Database("vehicleassist_test")
	repo := NewServiceRequestRepository(db)
	coll := db.Collection("service_requests")

	now := time.Now().UTC().Truncate(time.Second)
	request := &domain.ServiceRequest{
		CustomerID:       primitive.NewObjectID().Hex(),
		VehicleType:      domain.VehicleCar,
		ContactPhone:     "0812345678",
		Province:         "กรุงเทพมหานคร",
		AddressLine:      "test address",
		IssueDescription: "test",
		Status:           domain.RequestPending,
		History:          []domain.ServiceRequestEvent{{Status: domain.RequestPending, Note: "created", ActorID: "test", At: now}},
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	if err := repo.Create(ctx, request); err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { removeIfPresent(ctx, coll, request.ID) })

	shopA := primitive.NewObjectID().Hex()
	shopB := primitive.NewObjectID().Hex()
	eventFor := func(actor string) domain.ServiceRequestEvent {
		return domain.ServiceRequestEvent{Status: domain.RequestAccepted, Note: "อู่รับงานแล้ว", ActorID: actor, At: now}
	}

	// Two shops accept at the same time: exactly one must win.
	var wg sync.WaitGroup
	results := make(chan error, 2)
	for _, shop := range []string{shopA, shopB} {
		wg.Add(1)
		go func(shopID string) {
			defer wg.Done()
			_, err := repo.Accept(ctx, request.ID, shopID, eventFor(shopID))
			results <- err
		}(shop)
	}
	wg.Wait()
	close(results)

	wins, taken := 0, 0
	for err := range results {
		switch {
		case err == nil:
			wins++
		case errors.Is(err, domain.ErrAlreadyTaken):
			taken++
		default:
			t.Fatalf("unexpected accept error: %v", err)
		}
	}
	if wins != 1 || taken != 1 {
		t.Fatalf("wins=%d taken=%d, want 1/1", wins, taken)
	}

	// The loser retrying again must still lose.
	if _, err := repo.Accept(ctx, request.ID, shopB, eventFor(shopB)); !errors.Is(err, domain.ErrAlreadyTaken) {
		t.Fatalf("retry err = %v, want ErrAlreadyTaken", err)
	}

	// Stored document has exactly one accepted event from the winner.
	stored, err := repo.FindByID(ctx, request.ID)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if stored.Status != domain.RequestAccepted || (stored.ShopID != shopA && stored.ShopID != shopB) {
		t.Fatalf("stored = status %s shop %s", stored.Status, stored.ShopID)
	}
	acceptedEvents := 0
	for _, event := range stored.History {
		if event.Status == domain.RequestAccepted {
			acceptedEvents++
		}
	}
	if acceptedEvents != 1 {
		t.Fatalf("accepted events = %d, want 1", acceptedEvents)
	}

	// ShopJobs lists: winner has the job, loser has none.
	winnerID, loserID := stored.ShopID, shopA
	if loserID == winnerID {
		loserID = shopB
	}
	winnerJobs, total, err := repo.List(ctx, domain.ServiceRequestFilter{ShopID: winnerID}, 1, 20)
	if err != nil || total != 1 || len(winnerJobs) != 1 || winnerJobs[0].ID != request.ID {
		t.Fatalf("winner jobs = %v (%d) err=%v", winnerJobs, total, err)
	}
	loserJobs, total, err := repo.List(ctx, domain.ServiceRequestFilter{ShopID: loserID}, 1, 20)
	if err != nil || total != 0 || len(loserJobs) != 0 {
		t.Fatalf("loser jobs = %v (%d) err=%v, want empty", loserJobs, total, err)
	}
}
