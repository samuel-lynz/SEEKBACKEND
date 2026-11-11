package repositories

import (
	"context"
	"errors"

	"github.com/samuel-lynz/SEEKBACKEND/internal/ledger/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type LedgerRepository struct {
	db *mongo.Database
}

func NewLedgerRepository(db *mongo.Database) *LedgerRepository {
	return &LedgerRepository{db: db}
}

func (r *LedgerRepository) PersistOrderAllocation(ctx context.Context, allocation models.OrderAllocation) (models.OrderAllocation, error) {
	collection := r.db.Collection("ledger_allocations")
	var existing models.OrderAllocation
	err := collection.FindOne(ctx, bson.M{"_id": allocation.ID}).Decode(&existing)
	if err == nil {
		if existing.SnapshotHash != allocation.SnapshotHash || existing.PaymentReference != allocation.PaymentReference {
			return models.OrderAllocation{}, models.ErrAllocationConflict
		}
		if existing.Status != "pending_payment" {
			return models.OrderAllocation{}, models.ErrAllocationConflict
		}
		return existing, nil
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return models.OrderAllocation{}, err
	}
	if _, err := collection.InsertOne(ctx, allocation); err != nil {
		if !mongo.IsDuplicateKeyError(err) {
			return models.OrderAllocation{}, err
		}
		if findErr := collection.FindOne(ctx, bson.M{"_id": allocation.ID}).Decode(&existing); findErr != nil {
			return models.OrderAllocation{}, findErr
		}
		if existing.SnapshotHash != allocation.SnapshotHash || existing.PaymentReference != allocation.PaymentReference || existing.Status != "pending_payment" {
			return models.OrderAllocation{}, models.ErrAllocationConflict
		}
		return existing, nil
	}
	return allocation, nil
}

func (r *LedgerRepository) InsertBalancedEntries(ctx context.Context, txs []models.LedgerTransaction) error {
	documents := make([]any, len(txs))
	for index := range txs {
		documents[index] = txs[index]
	}
	_, err := r.db.Collection("ledger_transactions").InsertMany(ctx, documents)
	return err
}

func (r *LedgerRepository) AccountBalances(ctx context.Context, accounts ...string) (map[string]int64, error) {
	balances := make(map[string]int64, len(accounts))
	if len(accounts) == 0 {
		return balances, nil
	}
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{"account": bson.M{"$in": accounts}}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id": "$account",
			"balance": bson.M{"$sum": bson.M{"$cond": bson.A{
				bson.M{"$eq": bson.A{"$direction", "credit"}},
				"$amount",
				bson.M{"$multiply": bson.A{"$amount", -1}},
			}}},
		}}},
	}
	cursor, err := r.db.Collection("ledger_transactions").Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var rows []struct {
		Account string `bson:"_id"`
		Balance int64  `bson:"balance"`
	}
	if err := cursor.All(ctx, &rows); err != nil {
		return nil, err
	}
	for _, row := range rows {
		balances[row.Account] = row.Balance
	}
	return balances, nil
}

func (r *LedgerRepository) PostBalancedEntries(ctx context.Context, txs []models.LedgerTransaction) error {
	session, err := r.db.Client().StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sessCtx mongo.SessionContext) (any, error) {
		documents := make([]any, len(txs))
		for index := range txs {
			documents[index] = txs[index]
		}
		_, err := r.db.Collection("ledger_transactions").InsertMany(sessCtx, documents)
		return nil, err
	})

	return err
}
