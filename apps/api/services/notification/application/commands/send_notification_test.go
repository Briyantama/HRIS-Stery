package commands

import (
	"context"
	"errors"
	"testing"

	"github.com/Briyantama/HRIS-Stery/services/notification/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"uuid"
)

// MockNotificationRepository implements domain.NotificationRepository for testing
type MockNotificationRepository struct {
	createdNotifications []*domain.Notification
	updatedNotifications []*domain.Notification
}

func (m *MockNotificationRepository) Create(ctx context.Context, notif *domain.Notification) error {
	m.createdNotifications = append(m.createdNotifications, notif)
	return nil
}

func (m *MockNotificationRepository) GetByID(ctx context.Context, tenantID domain.TenantID, id domain.NotificationID) (*domain.Notification, error) {
	return nil, nil
}

func (m *MockNotificationRepository) ListByRecipient(ctx context.Context, tenantID domain.TenantID, recipientID domain.RecipientID, filters domain.ListFilters) ([]*domain.Notification, error) {
	return nil, nil
}

func (m *MockNotificationRepository) CountByRecipient(ctx context.Context, tenantID domain.TenantID, recipientID domain.RecipientID, filters domain.ListFilters) (int, error) {
	return 0, nil
}

func (m *MockNotificationRepository) Update(ctx context.Context, notif *domain.Notification) error {
	m.updatedNotifications = append(m.updatedNotifications, notif)
	return nil
}

type sentEmail struct {
	to, subject, body string
}

type mockEmailSender struct {
	sent []sentEmail
	err  error
}

func (m *mockEmailSender) Send(_ context.Context, to, subject, body string) error {
	m.sent = append(m.sent, sentEmail{to: to, subject: subject, body: body})
	return m.err
}

type mockRecipientResolver struct {
	email string
	err   error
	calls int
}

func (m *mockRecipientResolver) ResolveEmail(_ context.Context, _ domain.TenantID, _ domain.RecipientID) (string, error) {
	m.calls++
	return m.email, m.err
}

func TestSendNotificationHandler_ValidCommand(t *testing.T) {
	mockRepo := &MockNotificationRepository{}
	handler := NewSendNotificationHandler(mockRepo)

	tenantID := uuid.NewV7().String()
	recipientID := uuid.NewV7().String()

	cmd := SendNotificationCommand{
		TenantID:    tenantID,
		RecipientID: recipientID,
		TemplateKey: "leave.requested",
		Variables: map[string]string{
			"employee_name": "John Doe",
		},
		Channels: []domain.ChannelType{domain.ChannelTypeEmail, domain.ChannelTypeInApp},
		Subject:  "Leave Request",
		Body:     "Your leave request has been submitted",
	}

	result, err := handler.Handle(context.Background(), cmd)

	require.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2, len(result.NotificationIDs))
	assert.Equal(t, 2, len(mockRepo.createdNotifications))
}

func TestSendNotificationHandler_InvalidRecipientID(t *testing.T) {
	mockRepo := &MockNotificationRepository{}
	handler := NewSendNotificationHandler(mockRepo)

	cmd := SendNotificationCommand{
		TenantID:    uuid.NewV7().String(),
		RecipientID: "invalid-uuid",
		TemplateKey: "leave.requested",
		Channels:    []domain.ChannelType{domain.ChannelTypeEmail},
	}

	_, err := handler.Handle(context.Background(), cmd)

	assert.Error(t, err)
}

func TestSendNotificationHandler_NoChannels(t *testing.T) {
	mockRepo := &MockNotificationRepository{}
	handler := NewSendNotificationHandler(mockRepo)

	cmd := SendNotificationCommand{
		TenantID:    uuid.NewV7().String(),
		RecipientID: uuid.NewV7().String(),
		TemplateKey: "leave.requested",
		Channels:    []domain.ChannelType{},
	}

	result, err := handler.Handle(context.Background(), cmd)

	require.NoError(t, err)
	assert.Equal(t, 0, len(result.NotificationIDs))
}

func TestSendNotificationHandler_EmailWithVariable(t *testing.T) {
	repo := &MockNotificationRepository{}
	sender := &mockEmailSender{}
	resolver := &mockRecipientResolver{email: "should-not-use@example.com"}
	handler := NewSendNotificationHandler(repo, WithEmailDelivery(sender, resolver))

	res, err := handler.Handle(context.Background(), SendNotificationCommand{
		TenantID:    uuid.NewV7().String(),
		RecipientID: uuid.NewV7().String(),
		TemplateKey: "leave.approved",
		Variables:   map[string]string{"email": "direct@example.com"},
		Channels:    []domain.ChannelType{domain.ChannelTypeEmail},
		Subject:     "Approved",
		Body:        "Your leave was approved",
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"SENT"}, res.Statuses)
	assert.Equal(t, 0, resolver.calls)
	require.Len(t, sender.sent, 1)
	assert.Equal(t, sentEmail{to: "direct@example.com", subject: "Approved", body: "Your leave was approved"}, sender.sent[0])
	require.Len(t, repo.updatedNotifications, 1)
	assert.Equal(t, domain.NotificationStatusSent, repo.updatedNotifications[0].Status())
	assert.Equal(t, "smtp", repo.updatedNotifications[0].DeliveryID())
}

func TestSendNotificationHandler_EmailResolvedFromRecipient(t *testing.T) {
	repo := &MockNotificationRepository{}
	sender := &mockEmailSender{}
	resolver := &mockRecipientResolver{email: "resolved@example.com"}
	handler := NewSendNotificationHandler(repo, WithEmailDelivery(sender, resolver))

	res, err := handler.Handle(context.Background(), SendNotificationCommand{
		TenantID:    uuid.NewV7().String(),
		RecipientID: uuid.NewV7().String(),
		TemplateKey: "leave.approved",
		Channels:    []domain.ChannelType{domain.ChannelTypeEmail},
		Subject:     "Approved",
		Body:        "Body",
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"SENT"}, res.Statuses)
	assert.Equal(t, 1, resolver.calls)
	require.Len(t, sender.sent, 1)
	assert.Equal(t, "resolved@example.com", sender.sent[0].to)
	require.Len(t, repo.updatedNotifications, 1)
	assert.Equal(t, domain.NotificationStatusSent, repo.updatedNotifications[0].Status())
}

func TestSendNotificationHandler_EmailSenderFailure(t *testing.T) {
	repo := &MockNotificationRepository{}
	sender := &mockEmailSender{err: errors.New("mailer: server does not offer STARTTLS")}
	resolver := &mockRecipientResolver{email: "alice@example.com"}
	handler := NewSendNotificationHandler(repo, WithEmailDelivery(sender, resolver))

	res, err := handler.Handle(context.Background(), SendNotificationCommand{
		TenantID:    uuid.NewV7().String(),
		RecipientID: uuid.NewV7().String(),
		TemplateKey: "leave.approved",
		Channels:    []domain.ChannelType{domain.ChannelTypeEmail},
		Subject:     "Approved",
		Body:        "Body",
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"FAILED"}, res.Statuses)
	require.Len(t, repo.updatedNotifications, 1)
	assert.Equal(t, domain.NotificationStatusFailed, repo.updatedNotifications[0].Status())
	assert.Contains(t, repo.updatedNotifications[0].DeliveryError(), "STARTTLS")
}

func TestSendNotificationHandler_EmailRecipientUnresolved(t *testing.T) {
	repo := &MockNotificationRepository{}
	sender := &mockEmailSender{}
	resolver := &mockRecipientResolver{email: ""}
	handler := NewSendNotificationHandler(repo, WithEmailDelivery(sender, resolver))

	res, err := handler.Handle(context.Background(), SendNotificationCommand{
		TenantID:    uuid.NewV7().String(),
		RecipientID: uuid.NewV7().String(),
		TemplateKey: "leave.approved",
		Channels:    []domain.ChannelType{domain.ChannelTypeEmail},
		Subject:     "Approved",
		Body:        "Body",
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"FAILED"}, res.Statuses)
	assert.Empty(t, sender.sent)
	require.Len(t, repo.updatedNotifications, 1)
	assert.Equal(t, domain.NotificationStatusFailed, repo.updatedNotifications[0].Status())
	assert.Equal(t, "recipient email not found", repo.updatedNotifications[0].DeliveryError())
}

func TestSendNotificationHandler_InAppSkipsEmailSender(t *testing.T) {
	repo := &MockNotificationRepository{}
	sender := &mockEmailSender{}
	resolver := &mockRecipientResolver{email: "alice@example.com"}
	handler := NewSendNotificationHandler(repo, WithEmailDelivery(sender, resolver))

	res, err := handler.Handle(context.Background(), SendNotificationCommand{
		TenantID:    uuid.NewV7().String(),
		RecipientID: uuid.NewV7().String(),
		TemplateKey: "leave.approved",
		Channels:    []domain.ChannelType{domain.ChannelTypeInApp},
		Subject:     "Approved",
		Body:        "Body",
	})

	require.NoError(t, err)
	assert.Equal(t, []string{"PENDING"}, res.Statuses)
	assert.Empty(t, sender.sent)
	assert.Equal(t, 0, resolver.calls)
	assert.Empty(t, repo.updatedNotifications)
}
