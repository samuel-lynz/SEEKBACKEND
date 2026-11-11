package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/repositories"
	catalogmodels "github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	ledgerrepos "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/repositories"
	ledgersvc "github.com/samuel-lynz/SEEKBACKEND/internal/ledger/services"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

var ErrPromotionInactive = errors.New("promotion is inactive, revoked, or ineligible")

const attributionWindow = 7 * 24 * time.Hour

type AffiliateService struct {
	repo *repositories.AffiliateRepository
	db   *mongo.Database
}

func NewAffiliateService(repo *repositories.AffiliateRepository, db *mongo.Database) *AffiliateService {
	return &AffiliateService{repo: repo, db: db}
}

func (s *AffiliateService) GetActiveProducts(ctx context.Context) ([]map[string]any, error) {
	return s.repo.GetActiveAffiliateProducts(ctx)
}

func (s *AffiliateService) ApplyProductPromotion(ctx context.Context, userID, productID string) (models.AffiliateProduct, error, int) {
	// Validate product availability
	product, err := s.repo.GetActiveProductByID(ctx, productID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return models.AffiliateProduct{}, errors.New("product is unavailable for affiliate promotion"), 404
		}
		return models.AffiliateProduct{}, errors.New("failed to validate affiliate product"), 500
	}

	// Check existing application
	existing, err := s.repo.FindAffiliateProductByUserAndProduct(ctx, userID, productID)
	if err == nil {
		return existing, nil, 200
	} else if err != mongo.ErrNoDocuments {
		return models.AffiliateProduct{}, errors.New("failed to check affiliate application"), 500
	}

	promotionID := primitive.NewObjectID().Hex()
	affiliateProduct := models.AffiliateProduct{
		ID:              "promo_" + promotionID,
		UserID:          userID,
		ProductID:       productID,
		VendorID:        product.VendorID,
		PromotionStatus: "pending",
		ReferralCode:    "ref_" + promotionID,
		CreatedAt:       time.Now().UTC(),
	}

	if err := s.repo.InsertAffiliateProduct(ctx, affiliateProduct); err != nil {
		return models.AffiliateProduct{}, errors.New("failed to submit promotion application"), 500
	}

	return affiliateProduct, nil, 201
}

func (s *AffiliateService) ApprovePromotion(ctx context.Context, promotionID string) error {
	promotion, err := s.repo.FindPromotionByID(ctx, promotionID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("pending promotion not found")
		}
		return errors.New("failed to load promotion")
	}

	if promotion.PromotionStatus != "pending" {
		return errors.New("pending promotion not found")
	}

	if _, err := s.repo.GetActiveProductByID(ctx, promotion.ProductID); err != nil {
		return errors.New("promotion product is unavailable")
	}

	matched, err := s.repo.ApprovePromotion(ctx, promotionID, time.Now().UTC())
	if err != nil {
		return errors.New("failed to approve promotion")
	}
	if matched != 1 {
		return errors.New("pending promotion not found")
	}

	return nil
}

func (s *AffiliateService) GetActiveAffiliateLinks(ctx context.Context, userID string) ([]string, error) {
	promotions, err := s.repo.GetActivePromotionsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	links := make([]string, 0, len(promotions))
	for _, promotion := range promotions {
		links = append(links, "https://seek.marketplace/r/"+promotion.ReferralCode)
	}
	return links, nil
}

func (s *AffiliateService) GetCommissions(ctx context.Context, userID string) ([]bson.M, error) {
	return s.repo.GetAffiliateCommissions(ctx, userID)
}

func (s *AffiliateService) GetBalance(ctx context.Context, userID string) (int64, int64, error) {
	pendingAccount := "liability:affiliate_pending:" + userID
	availableAccount := "liability:affiliate_available:" + userID
	balances, err := ledgersvc.NewLedgerService(ledgerrepos.NewLedgerRepository(s.db)).AccountBalances(ctx, pendingAccount, availableAccount)
	if err != nil {
		return 0, 0, err
	}
	return balances[pendingAccount], balances[availableAccount], nil
}

func (s *AffiliateService) ProcessReferralRedirect(ctx context.Context, referralCode string) (models.AffiliateProduct, catalogmodels.Product, time.Time, string, error) {
	promotion, err := s.repo.FindActivePromotionByReferralCode(ctx, referralCode)
	if err != nil {
		return models.AffiliateProduct{}, catalogmodels.Product{}, time.Time{}, "", errors.New("promotion not found or inactive")
	}

	product, err := s.repo.GetActiveProductByID(ctx, promotion.ProductID)
	if err != nil || product.VendorID != promotion.VendorID {
		return models.AffiliateProduct{}, catalogmodels.Product{}, time.Time{}, "", errors.New("promotion product is unavailable")
	}

	visitorBytes := make([]byte, 16)
	if _, err := rand.Read(visitorBytes); err != nil {
		return models.AffiliateProduct{}, catalogmodels.Product{}, time.Time{}, "", errors.New("failed to record attribution")
	}

	now := time.Now().UTC()
	expiresAt := now.Add(attributionWindow)
	visitorID := hex.EncodeToString(visitorBytes)

	attribution := models.Attribution{
		ID:                primitive.NewObjectID().Hex(),
		PromotionID:       promotion.ID,
		AffiliateUserID:   promotion.UserID,
		ProductID:         promotion.ProductID,
		ClickTime:         now,
		Expiry:            expiresAt,
		OpaqueVisitorID:   visitorID,
		EligibilityStatus: "valid",
	}

	if err := s.repo.InsertAttribution(ctx, attribution); err != nil {
		return models.AffiliateProduct{}, catalogmodels.Product{}, time.Time{}, "", errors.New("failed to record attribution")
	}

	return promotion, product, expiresAt, visitorID, nil
}
