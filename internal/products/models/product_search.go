package models

import (
	"github.com/samuel-lynz/SEEKBACKEND/internal/catalog/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type SearchCursor struct {
	Sort       string `json:"sort"`
	ID         string `json:"id"`
	PriceMinor int64  `json:"price_minor,omitempty"`
	CreatedAt  int64  `json:"created_at,omitempty"`
}

type SearchResult struct {
	Product models.Product
	MongoID primitive.ObjectID
}
