package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/samuel-lynz/SEEKBACKEND/internal/admin/models"
	"github.com/samuel-lynz/SEEKBACKEND/internal/admin/repositories"
)

type AdminService struct {
	repo *repositories.AdminRepository
}

func NewAdminService(repo *repositories.AdminRepository) *AdminService {
	return &AdminService{repo: repo}
}

func (s *AdminService) RecordAuditLog(ctx context.Context, adminID, action, target, details string) error {
	entry := models.AuditLogEntry{
		AdminUserID:    adminID,
		Action:         action,
		TargetResource: target,
		Details:        details,
		Timestamp:      time.Now(),
	}

	if err := s.repo.InsertAuditLog(ctx, entry); err != nil {
		slog.Error("failed to write admin audit log", "error", err, "action", action)
		return err
	}

	slog.Info("admin action audited",
		"admin_user_id", adminID,
		"action", action,
		"target", target,
	)

	return nil
}

func (s *AdminService) VerifyVendor(ctx context.Context, adminUserID, vendorID string) error {
	if err := s.repo.VerifyVendor(ctx, vendorID); err != nil {
		return err
	}

	slog.Info("admin verified vendor",
		"admin_user_id", adminUserID,
		"vendor_id", vendorID,
		"timestamp", time.Now(),
	)
	return nil
}

func (s *AdminService) ModerateProduct(ctx context.Context, productID, action string) (string, error) {
	newState := "active"
	if action == "archive" {
		newState = "archived"
	}

	if err := s.repo.UpdateProductStatus(ctx, productID, newState); err != nil {
		return "", err
	}
	return newState, nil
}

func (s *AdminService) GetReconciliationExceptions(ctx context.Context) ([]map[string]any, error) {
	return s.repo.GetUnresolvedReconciliationExceptions(ctx)
}

func (s *AdminService) ResolveReconciliationException(ctx context.Context, adminUserID, exceptionID string) error {
	if err := s.repo.ResolveReconciliationException(ctx, exceptionID, adminUserID); err != nil {
		return err
	}

	slog.Info("admin resolved reconciliation exception",
		"admin_user_id", adminUserID,
		"exception_id", exceptionID,
		"timestamp", time.Now(),
	)
	return nil
}
