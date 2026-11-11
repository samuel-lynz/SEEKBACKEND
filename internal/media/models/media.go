package models

import (
	"time"
)

type PresignRequest struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"` // e.g., "image/jpeg", "video/mp4", "application/pdf"
	Purpose     string `json:"purpose"`      // e.g., "product_image", "product_video", "kyc_document"
}

type AssetRecord struct {
	ID          string    `bson:"_id" json:"asset_id"`
	UploaderID  string    `bson:"uploader_id" json:"uploader_id"`
	Purpose     string    `bson:"purpose" json:"purpose"`
	ObjectKey   string    `bson:"object_key" json:"object_key"`
	ContentType string    `bson:"content_type" json:"content_type"`
	PublicURL   string    `bson:"public_url" json:"file_url"`
	Status      string    `bson:"status" json:"status"`
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
}
