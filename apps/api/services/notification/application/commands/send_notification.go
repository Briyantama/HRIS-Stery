package commands

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Briyantama/HRIS-Stery/services/notification/domain"
)

type SendNotificationCommand struct {
	TenantID    string
	RecipientID string
	TemplateKey string
	Variables   map[string]string
	Channels    []domain.ChannelType
	Subject     string
	Body        string
}

type SendNotificationResult struct {
	NotificationIDs []string
	Statuses        []string
}

type SendNotificationHandler interface {
	Handle(ctx context.Context, cmd SendNotificationCommand) (*SendNotificationResult, error)
}

type SendOption func(*SendNotificationHandlerImpl)

func WithEmailDelivery(sender domain.EmailSender, resolver domain.RecipientResolver) SendOption {
	return func(h *SendNotificationHandlerImpl) {
		h.emailSender = sender
		h.recipientResolver = resolver
	}
}

type SendNotificationHandlerImpl struct {
	notificationRepo  domain.NotificationRepository
	emailSender       domain.EmailSender
	recipientResolver domain.RecipientResolver
}

func NewSendNotificationHandler(notificationRepo domain.NotificationRepository, opts ...SendOption) SendNotificationHandler {
	h := &SendNotificationHandlerImpl{
		notificationRepo: notificationRepo,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(h)
		}
	}
	return h
}

func (h *SendNotificationHandlerImpl) Handle(ctx context.Context, cmd SendNotificationCommand) (*SendNotificationResult, error) {
	tenantID := domain.MustNewTenantID(cmd.TenantID)
	recipientID, err := domain.NewRecipientID(cmd.RecipientID)
	if err != nil {
		return nil, fmt.Errorf("send notification: %w", err)
	}

	result := &SendNotificationResult{
		NotificationIDs: make([]string, 0, len(cmd.Channels)),
		Statuses:        make([]string, 0, len(cmd.Channels)),
	}

	// Create a notification for each channel
	for _, channel := range cmd.Channels {
		notif, err := domain.NewNotification(
			tenantID,
			recipientID,
			channel,
			cmd.TemplateKey,
			cmd.Variables,
			cmd.Subject,
			cmd.Body,
		)
		if err != nil {
			return nil, fmt.Errorf("send notification: create aggregate: %w", err)
		}

		if err := h.notificationRepo.Create(ctx, notif); err != nil {
			return nil, fmt.Errorf("send notification: persist: %w", err)
		}

		if channel == domain.ChannelTypeEmail && h.emailSender != nil {
			h.deliverEmail(ctx, notif, tenantID, recipientID, cmd)
		}

		result.NotificationIDs = append(result.NotificationIDs, notif.ID().String())
		result.Statuses = append(result.Statuses, notif.Status().String())
	}

	return result, nil
}

func (h *SendNotificationHandlerImpl) deliverEmail(
	ctx context.Context,
	notif *domain.Notification,
	tenantID domain.TenantID,
	recipientID domain.RecipientID,
	cmd SendNotificationCommand,
) {
	to := strings.TrimSpace(cmd.Variables["email"])
	if to == "" && h.recipientResolver != nil {
		resolved, err := h.recipientResolver.ResolveEmail(ctx, tenantID, recipientID)
		if err != nil {
			h.failAndUpdate(ctx, notif, err.Error())
			return
		}
		to = strings.TrimSpace(resolved)
	}
	if to == "" {
		h.failAndUpdate(ctx, notif, "recipient email not found")
		return
	}

	if err := h.emailSender.Send(ctx, to, cmd.Subject, cmd.Body); err != nil {
		h.failAndUpdate(ctx, notif, err.Error())
		return
	}
	_ = notif.MarkSent("smtp")
	if err := h.notificationRepo.Update(ctx, notif); err != nil {
		slog.ErrorContext(ctx, "update notification sent status failed", "notification_id", notif.ID().String(), "error", err)
	}
}

func (h *SendNotificationHandlerImpl) failAndUpdate(ctx context.Context, notif *domain.Notification, reason string) {
	_ = notif.MarkFailed(reason)
	if err := h.notificationRepo.Update(ctx, notif); err != nil {
		slog.ErrorContext(ctx, "update notification failed status failed", "notification_id", notif.ID().String(), "error", err)
	}
}
