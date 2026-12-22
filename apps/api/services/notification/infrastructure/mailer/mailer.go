// Package mailer sends email through an SMTP server, upgrading the connection with STARTTLS.
package mailer

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/Briyantama/HRIS-Stery/services/notification/domain"
)

const dialTimeout = 10 * time.Second

var (
	// ErrSTARTTLSUnsupported means the server did not offer STARTTLS and plaintext is not allowed.
	ErrSTARTTLSUnsupported = errors.New("mailer: server does not offer STARTTLS")
	errHeaderInjection     = errors.New("mailer: header value contains a line break")
)

// Config locates the server. Zero Username means no authentication.
type Config struct {
	Host      string
	Port      int
	Username  string
	Password  string
	FromEmail string
	FromName  string
	// RequireTLS makes STARTTLS mandatory; false is for local dev servers only (SMTP_TLS_ENABLED=false).
	RequireTLS bool
	// RootCAs overrides the system roots when verifying the server certificate (tests).
	RootCAs *x509.CertPool
}

// Sender delivers plain-text mail. ponytail: STARTTLS only (port 587); add implicit TLS (465) when a provider needs it.
type Sender struct{ cfg Config }

var _ domain.EmailSender = (*Sender)(nil)

func New(cfg Config) *Sender { return &Sender{cfg: cfg} }

// Send delivers one plain-text message to one recipient.
func (s *Sender) Send(ctx context.Context, to, subject, body string) error {
	if _, err := mail.ParseAddress(to); err != nil {
		return fmt.Errorf("mailer: recipient: %w", err)
	}
	from := mail.Address{Name: s.cfg.FromName, Address: s.cfg.FromEmail}
	for _, v := range []string{to, subject, from.String()} {
		if strings.ContainsAny(v, "\r\n") {
			return errHeaderInjection
		}
	}

	addr := net.JoinHostPort(s.cfg.Host, strconv.Itoa(s.cfg.Port))
	dialer := net.Dialer{Timeout: dialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("mailer: dial: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(2 * dialTimeout))
	}
	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("mailer: greeting: %w", err)
	}
	defer func() { _ = client.Close() }()

	if ok, _ := client.Extension("STARTTLS"); ok {
		tlsCfg := &tls.Config{ServerName: s.cfg.Host, MinVersion: tls.VersionTLS12, RootCAs: s.cfg.RootCAs}
		if err := client.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("mailer: starttls: %w", err)
		}
	} else if s.cfg.RequireTLS {
		return ErrSTARTTLSUnsupported
	}
	if s.cfg.Username != "" {
		// PlainAuth itself refuses to send credentials over an unencrypted non-local connection.
		if err := client.Auth(smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.Host)); err != nil {
			return fmt.Errorf("mailer: auth: %w", err)
		}
	}
	if err := client.Mail(s.cfg.FromEmail); err != nil {
		return fmt.Errorf("mailer: mail from: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("mailer: rcpt to: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("mailer: data: %w", err)
	}
	msg := "From: " + from.String() + "\r\nTo: " + to + "\r\nSubject: " + mime.QEncoding.Encode("utf-8", subject) +
		"\r\nDate: " + time.Now().UTC().Format(time.RFC1123Z) +
		"\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n" +
		strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n") + "\r\n"
	if _, err := w.Write([]byte(msg)); err != nil {
		return fmt.Errorf("mailer: write body: %w", err)
	}
	if err := w.Close(); err != nil {
		return fmt.Errorf("mailer: finish data: %w", err)
	}
	return client.Quit()
}
