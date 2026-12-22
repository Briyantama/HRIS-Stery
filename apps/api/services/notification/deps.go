package notification

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Briyantama/HRIS-Stery/internal/config"
	"github.com/Briyantama/HRIS-Stery/services/notification/application/commands"
	"github.com/Briyantama/HRIS-Stery/services/notification/application/queries"
	"github.com/Briyantama/HRIS-Stery/services/notification/domain"
	"github.com/Briyantama/HRIS-Stery/services/notification/infrastructure/mailer"
	"github.com/Briyantama/HRIS-Stery/services/notification/infrastructure/postgres"
	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Deps is everything the notification service needs from the process.
type Deps struct {
	Pool     *pgxpool.Pool
	Verifier authn.Verifier
	SMTP     config.SMTP
	Sender   domain.EmailSender // optional override (tests); nil uses SMTP or mock log sender
}

type logEmailSender struct{}

func (logEmailSender) Send(ctx context.Context, to, subject, _ string) error {
	slog.InfoContext(ctx, "email delivery skipped (mock: SMTP_HOST empty)", "to", to, "subject", subject)
	return nil
}

// ponytail: process-level SMTP config only; add per-tenant override via ChannelConfigRepository when multi-tenant custom SMTP relays are needed.
func newSendHandler(d Deps) commands.SendNotificationHandler {
	sender := d.Sender
	if sender == nil {
		if d.SMTP.Host != "" {
			sender = mailer.New(mailer.Config{
				Host:       d.SMTP.Host,
				Port:       d.SMTP.Port,
				Username:   d.SMTP.Username,
				Password:   d.SMTP.Password,
				FromEmail:  d.SMTP.FromEmail,
				FromName:   d.SMTP.FromName,
				RequireTLS: d.SMTP.TLSEnabled,
			})
		} else {
			sender = logEmailSender{}
		}
	}
	return commands.NewSendNotificationHandler(
		postgres.NewNotificationRepository(d.Pool),
		commands.WithEmailDelivery(sender, postgres.NewRecipientResolver(d.Pool)),
	)
}

// Build wires repositories and handlers into the HTTP handler.
func Build(d Deps) (*HTTPHandler, error) {
	if d.Pool == nil {
		return nil, errors.New("notification: Deps.Pool is required")
	}
	if d.Verifier == nil {
		return nil, errors.New("notification: Deps.Verifier is required")
	}
	notifications := postgres.NewNotificationRepository(d.Pool)
	configs := postgres.NewChannelConfigRepository(d.Pool)
	return NewHTTPHandler(
		newSendHandler(d),
		commands.NewMarkNotificationReadHandler(notifications),
		commands.NewUpdateChannelConfigHandler(configs),
		queries.NewListNotificationsHandler(notifications),
		queries.NewGetDeliveryStatusHandler(notifications),
		d.Verifier,
	), nil
}
