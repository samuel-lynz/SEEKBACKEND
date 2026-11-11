package repositories

import (
	"context"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/models"
	catalogModels "github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type AffiliateRepository struct {
	db *mongo.Database
}

func NewAffiliateRepository(db *mongo.Database) *AffiliateRepository {
	return &AffiliateRepository{db: db}
}

func (r *AffiliateRepository) GetActiveAffiliateProducts(ctx context.Context) ([]map[string]any, error) {
	collection := r.db.Collection("products")
	cursor, err := collection.Find(ctx, bson.M{"affiliate.enabled": true, "status": "active"})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var products []map[string]any
	if err := cursor.All(ctx, &products); err != nil {
		return nil, err
	}
	return products, nil
}

func (r *AffiliateRepository) GetActiveProductByID(ctx context.Context, productID string) (catalogModels.Product, error) {
	var product catalogModels.Product
	err := r.db.Collection("products").FindOne(ctx, bson.M{
		"id":                productID,
		"status":            "active",
		"affiliate.enabled": true,
	}).Decode(&product)
	return product, err
}

func (r *AffiliateRepository) FindAffiliateProductByUserAndProduct(ctx context.Context, userID, productID string) (models.AffiliateProduct, error) {
	var existing models.AffiliateProduct
	err := r.db.Collection("affiliate_products").FindOne(ctx, bson.M{"user_id": userID, "product_id": productID}).Decode(&existing)
	return existing, err
}

func (r *AffiliateRepository) InsertAffiliateProduct(ctx context.Context, product models.AffiliateProduct) error {
	_, err := r.db.Collection("affiliate_products").InsertOne(ctx, product)
	return err
}

func (r *AffiliateRepository) FindPromotionByID(ctx context.Context, promotionID string) (models.AffiliateProduct, error) {
	var promotion models.AffiliateProduct
	err := r.db.Collection("affiliate_products").FindOne(ctx, bson.M{"_id": promotionID}).Decode(&promotion)
	return promotion, err
}

func (r *AffiliateRepository) ApprovePromotion(ctx context.Context, promotionID string, approvedAt time.Time) (int64, error) {
	result, err := r.db.Collection("affiliate_products").UpdateOne(ctx,
		bson.M{"_id": promotionID, "promotion_status": "pending"},
		bson.M{"$set": bson.M{"promotion_status": "active", "approved_at": approvedAt}},
	)
	if err != nil {
		return 0, err
	}
	return result.MatchedCount, nil
}

func (r *AffiliateRepository) GetActivePromotionsByUserID(ctx context.Context, userID string) ([]models.AffiliateProduct, error) {
	cursor, err := r.db.Collection("affiliate_products").Find(ctx, bson.M{
		"user_id":          userID,
		"promotion_status": "active",
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var promotions []models.AffiliateProduct
	if err := cursor.All(ctx, &promotions); err != nil {
		return nil, err
	}
	return promotions, nil
}

func (r *AffiliateRepository) GetAffiliateCommissions(ctx context.Context, userID string) ([]bson.M, error) {
	cursor, err := r.db.Collection("affiliate_commissions").Find(ctx, bson.M{"affiliate_user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var commissions []bson.M
	if err := cursor.All(ctx, &commissions); err != nil {
		return nil, err
	}
	return commissions, nil
}

func (r *AffiliateRepository) FindActivePromotionByReferralCode(ctx context.Context, referralCode string) (models.AffiliateProduct, error) {
	var promotion models.AffiliateProduct
	err := r.db.Collection("affiliate_products").FindOne(ctx, bson.M{
		"referral_code":    referralCode,
		"promotion_status": "active",
	}).Decode(&promotion)
	return promotion, err
}

func (r *AffiliateRepository) InsertAttribution(ctx context.Context, attribution models.Attribution) error {
	_, err := r.db.Collection("affiliate_attributions").InsertOne(ctx, attribution)
	return err
}
