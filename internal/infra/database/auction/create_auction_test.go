package auction

import (
	"context"
	"errors"
	"fullcycle-auction_go/internal/entity/auction_entity"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"testing"
	"time"
)

type mockCollection struct {
	insertErr    error
	updateErr    error
	insertedDoc  interface{}
	updateFilter interface{}
	updateDoc    interface{}
	updateCalled chan struct{}
}

func newMockCollection() *mockCollection {
	return &mockCollection{updateCalled: make(chan struct{}, 1)}
}

func (m *mockCollection) InsertOne(ctx context.Context, document interface{}, opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error) {
	m.insertedDoc = document
	return &mongo.InsertOneResult{}, m.insertErr
}

func (m *mockCollection) UpdateOne(ctx context.Context, filter interface{}, update interface{}, opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	m.updateFilter = filter
	m.updateDoc = update
	select {
	case m.updateCalled <- struct{}{}:
	default:
	}
	return &mongo.UpdateResult{}, m.updateErr
}

func (m *mockCollection) FindOne(ctx context.Context, filter interface{}, opts ...*options.FindOneOptions) *mongo.SingleResult {
	return nil
}

func (m *mockCollection) Find(ctx context.Context, filter interface{}, opts ...*options.FindOptions) (*mongo.Cursor, error) {
	return nil, nil
}

func buildAuction() *auction_entity.Auction {
	return &auction_entity.Auction{
		Id:          "auction-id",
		ProductName: "Console",
		Category:    "games",
		Description: "A mint condition console ready for auction",
		Condition:   auction_entity.New,
		Status:      auction_entity.Active,
		Timestamp:   time.Now(),
	}
}

func TestCreateAuctionReturnsErrorWhenInsertFails(t *testing.T) {
	mockColl := newMockCollection()
	mockColl.insertErr = errors.New("insert failed")
	repo := &AuctionRepository{Collection: mockColl}

	err := repo.CreateAuction(context.Background(), buildAuction())
	if err == nil {
		t.Fatalf("expected error when insert fails")
	}

	select {
	case <-mockColl.updateCalled:
		t.Fatalf("update should not be attempted when insert fails")
	default:
	}
}

func TestCreateAuctionCompletesAuctionAfterDuration(t *testing.T) {
	t.Setenv("AUCTION_DURATION", "5ms")
	mockColl := newMockCollection()
	repo := &AuctionRepository{Collection: mockColl}

	if err := repo.CreateAuction(context.Background(), buildAuction()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	select {
	case <-mockColl.updateCalled:
		update, ok := mockColl.updateDoc.(bson.M)
		if !ok {
			t.Fatalf("update document should be a bson.M")
		}

		updatedAuction, ok := update["$set"].(*AuctionEntityMongo)
		if !ok {
			t.Fatalf("$set value should be an AuctionEntityMongo")
		}

		if updatedAuction.Status != auction_entity.Completed {
			t.Fatalf("expected auction status to be completed, got %v", updatedAuction.Status)
		}

		filter, ok := mockColl.updateFilter.(bson.M)
		if !ok || filter["_id"] != updatedAuction.Id {
			t.Fatalf("update filter should target the inserted auction")
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatalf("timed out waiting for asynchronous auction completion")
	}
}
