package affiliates

import (
	"net/http"

	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/handlers"
	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/repositories"
	"github.com/samuel-lynz/SEEKBACKEND/internal/affiliates/services"
	"go.mongodb.org/mongo-driver/mongo"
)

type AffiliateProduct = models.AffiliateProduct

func newAffiliateService(db *mongo.Database) *services.AffiliateService {
	repo := repositories.NewAffiliateRepository(db)
	return services.NewAffiliateService(repo, db)
}

func HandleApprovePromotion(db *mongo.Database) http.HandlerFunc {
	return handlers.HandleApprovePromotion(newAffiliateService(db))
}

func HandleGetAffiliateBalance(db *mongo.Database) http.HandlerFunc {
	return handlers.HandleGetAffiliateBalance(newAffiliateService(db))
}

func HandleGetAffiliateCommissions(db *mongo.Database) http.HandlerFunc {
	return handlers.HandleGetAffiliateCommissions(newAffiliateService(db))
}
