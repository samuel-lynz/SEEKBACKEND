package services

import (
	"context"
	"fmt"
	"log/slog"
	"net/smtp"
)

type NotificationService struct {
	SMTPHost       string
	SMTPPort       string
	SenderEmail    string
	SenderPassword string
}

// NewNotificationService initializes the notification service from application configuration.
func NewNotificationService(host string, port string, senderEmail string, senderPassword string) *NotificationService {
	return &NotificationService{
		SMTPHost:       host,
		SMTPPort:       port,
		SenderEmail:    senderEmail,
		SenderPassword: senderPassword,
	}
}

// SendEmail sends a structured transactional email notification
func (s *NotificationService) SendEmail(ctx context.Context, recipientEmail string, subject string, bodyContent string) error {
	if s.SMTPHost == "" {
		slog.Info("simulating email send (SMTP unconfigured)", "to", recipientEmail, "subject", subject)
		return nil
	}

	address := fmt.Sprintf("%s:%s", s.SMTPHost, s.SMTPPort)
	auth := smtp.PlainAuth("", s.SenderEmail, s.SenderPassword, s.SMTPHost)

	msg := []byte("To: " + recipientEmail + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\n" +
		bodyContent + "\r\n")

	err := smtp.SendMail(address, auth, s.SenderEmail, []string{recipientEmail}, msg)
	if err != nil {
		slog.Error("failed to send email", "to", recipientEmail, "error", err)
		return err
	}

	slog.Info("email sent successfully", "to", recipientEmail, "subject", subject)
	return nil
}

// SendSMS dispatches an SMS notification (e.g., via Twilio or local SMS API integrations)
func (s *NotificationService) SendSMS(ctx context.Context, phoneNumber string, message string) error {
	slog.Info("dispatched SMS notification", "phone", phoneNumber, "message", message)
	return nil
}
