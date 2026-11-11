package services

import (
	"context"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/media/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/media/repositories"
)

var (
	purposePattern       = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
	ErrInvalidMediaInput = errors.New("filename, content_type, or purpose is invalid")
)

type MediaService struct {
	repo          *repositories.MediaRepository
	presigner     *R2Presigner
	storageBucket string
	publicBaseURL string
}

func NewMediaService(repo *repositories.MediaRepository, presigner *R2Presigner, storageBucket string, publicBaseURL string) *MediaService {
	return &MediaService{
		repo:          repo,
		presigner:     presigner,
		storageBucket: storageBucket,
		publicBaseURL: publicBaseURL,
	}
}

func (s *MediaService) GeneratePresignData(ctx context.Context, userID string, req models.PresignRequest) (map[string]any, error) {
	if s.presigner == nil || s.storageBucket == "" || s.publicBaseURL == "" {
		return nil, errors.New("Cloudflare R2 storage is not configured")
	}

	filename := path.Base(strings.TrimSpace(req.Filename))
	if filename == "." || filename == "/" || strings.ContainsAny(filename, `/\\`) || len(filename) > 200 ||
		req.ContentType == "" || len(req.ContentType) > 128 || strings.ContainsAny(req.ContentType, "\r\n") || !purposePattern.MatchString(req.Purpose) {
		return nil, ErrInvalidMediaInput
	}

	// Support both image, video, and permitted document content types
	contentTypeLower := strings.ToLower(req.ContentType)
	isSupportedType := strings.HasPrefix(contentTypeLower, "image/") ||
		strings.HasPrefix(contentTypeLower, "video/") ||
		contentTypeLower == "application/pdf"

	if !isSupportedType {
		return nil, ErrInvalidMediaInput
	}

	userPrefix := userID
	if len(userPrefix) > 4 {
		userPrefix = userPrefix[:4]
	}

	assetID := fmt.Sprintf("asset_%s_%d", userPrefix, time.Now().UnixNano())
	objectKey := fmt.Sprintf("uploads/%s/%s_%s", req.Purpose, assetID, filename)
	now := time.Now()

	uploadURL := s.presigner.PresignPutObject(s.storageBucket, objectKey, req.ContentType, now)
	publicFileURL := strings.TrimRight(s.publicBaseURL, "/") + "/" + awsURIEncodePath(objectKey)

	assetRecord := models.AssetRecord{
		ID:          assetID,
		UploaderID:  userID,
		Purpose:     req.Purpose,
		ObjectKey:   objectKey,
		ContentType: req.ContentType,
		PublicURL:   publicFileURL,
		Status:      "pending_upload",
		CreatedAt:   now,
	}

	if err := s.repo.InsertAssetRecord(ctx, assetRecord); err != nil {
		return nil, errors.New("failed to initialize asset record")
	}

	return map[string]any{
		"asset_id":         assetID,
		"upload_url":       uploadURL,
		"upload_method":    "PUT",
		"required_headers": map[string]string{"Content-Type": req.ContentType},
		"expires_in":       int((15 * time.Minute).Seconds()),
		"file_url":         publicFileURL,
	}, nil
}
