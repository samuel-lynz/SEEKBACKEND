package repositories

import (
	"context"
	"fmt"

	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	productmodels "github.com/samuel-lynz/SEEKBACKEND/internal/products/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductRepository struct {
	db *mongo.Database
}

func NewProductRepository(db *mongo.Database) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) EnsureSearchIndexes(ctx context.Context) error {
	collection := r.db.Collection("products")
	cursor, err := collection.Indexes().List(ctx)
	if err != nil {
		return fmt.Errorf("list product indexes: %w", err)
	}
	var indexes []bson.M
	if err := cursor.All(ctx, &indexes); err != nil {
		_ = cursor.Close(ctx)
		return fmt.Errorf("read product indexes: %w", err)
	}
	_ = cursor.Close(ctx)

	for _, index := range indexes {
		keys, ok := index["key"].(bson.M)
		if !ok || keys["name"] != "text" {
			continue
		}
		if keys["description"] == "text" {
			return nil
		}
		name, _ := index["name"].(string)
		if name != "product_name_text" {
			return fmt.Errorf("existing product text index %q does not cover name and description", name)
		}
		if _, err := collection.Indexes().DropOne(ctx, name); err != nil {
			return fmt.Errorf("replace legacy product text index: %w", err)
		}
	}

	_, err = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "name", Value: "text"}, {Key: "description", Value: "text"}},
		Options: options.Index().SetName("product_name_text"),
	})
	if err != nil {
		return fmt.Errorf("create product text index: %w", err)
	}
	return nil
}

func (r *ProductRepository) SearchProducts(ctx context.Context, filter bson.M, findOpts *options.FindOptions) ([]productmodels.SearchResult, error) {
	collection := r.db.Collection("products")
	cursorResult, err := collection.Find(ctx, filter, findOpts)
	if err != nil {
		return nil, err
	}
	defer cursorResult.Close(ctx)

	var results []productmodels.SearchResult
	for cursorResult.Next(ctx) {
		raw := cursorResult.Current
		var product models.Product
		if err := bson.Unmarshal(raw, &product); err != nil {
			return nil, err
		}
		mongoID, ok := raw.Lookup("_id").ObjectIDOK()
		if !ok {
			return nil, fmt.Errorf("product record has an invalid database ID")
		}
		results = append(results, productmodels.SearchResult{Product: product, MongoID: mongoID})
	}
	if err := cursorResult.Err(); err != nil {
		return nil, err
	}
	return results, nil
}
