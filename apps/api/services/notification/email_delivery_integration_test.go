package notification_test

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"math/big"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Briyantama/HRIS-Stery/internal/testdb"
	"github.com/Briyantama/HRIS-Stery/services/notification"
	"github.com/Briyantama/HRIS-Stery/services/notification/infrastructure/mailer"
	"github.com/Briyantama/stery-kit/go/authn"
	"github.com/Briyantama/stery-kit/go/pgtenant"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"uuid"
)

type smtpTestVerifier struct {
	tenantID string
	userID   string
}

func (v smtpTestVerifier) Verify(_ context.Context, _ string) (authn.Claims, error) {
	return authn.Claims{
		UserID:   v.userID,
		TenantID: v.tenantID,
		Roles:    []string{"hr_admin"},
	}, nil
}

type fakeSMTPServer struct {
	addr   net.Addr
	pool   *x509.CertPool
	secure chan bool
	data   chan string
}

func newFakeSMTPServer(t *testing.T, offerTLS bool) *fakeSMTPServer {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "fake"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	f := &fakeSMTPServer{
		addr:   ln.Addr(),
		pool:   pool,
		secure: make(chan bool, 1),
		data:   make(chan string, 1),
	}

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		secure := false
		r, w := bufio.NewReader(conn), func(s string) { _, _ = conn.Write([]byte(s + "\r\n")) }
		w("220 fake ESMTP")
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			switch cmd := strings.ToUpper(strings.TrimSpace(line)); {
			case strings.HasPrefix(cmd, "EHLO"):
				if offerTLS && !secure {
					w("250-fake\r\n250 STARTTLS")
				} else {
					w("250 fake")
				}
			case cmd == "STARTTLS" && offerTLS:
				w("220 go ahead")
				tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}})
				if tc.Handshake() != nil {
					return
				}
				conn, r, secure = tc, bufio.NewReader(tc), true
				w = func(s string) { _, _ = tc.Write([]byte(s + "\r\n")) }
			case strings.HasPrefix(cmd, "MAIL"), strings.HasPrefix(cmd, "RCPT"):
				w("250 ok")
			case cmd == "DATA":
				w("354 go")
				var sb strings.Builder
				for {
					l, err := r.ReadString('\n')
					if err != nil || l == ".\r\n" {
						break
					}
					sb.WriteString(l)
				}
				f.secure <- secure
				f.data <- sb.String()
				w("250 queued")
			case cmd == "QUIT":
				w("221 bye")
				return
			default:
				w("502 no")
			}
		}
	}()
	return f
}

func (f *fakeSMTPServer) mailerConfig(requireTLS bool) mailer.Config {
	_, portStr, _ := net.SplitHostPort(f.addr.String())
	port, _ := strconv.Atoi(portStr)
	return mailer.Config{
		Host:       "127.0.0.1",
		Port:       port,
		FromEmail:  "no-reply@example.com",
		FromName:   "HRIS",
		RequireTLS: requireTLS,
		RootCAs:    f.pool,
	}
}

func TestEmailDelivery_STARTTLSIntegration(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	tenantID := uuid.NewV7().String()
	recipientID := uuid.NewV7().String()
	recipientEmail := "alice@example.com"

	if _, err := pool.Exec(ctx,
		`INSERT INTO auth.tenants (id, slug, company_name) VALUES ($1, $2, $3)`,
		tenantID, "smtp-test-"+tenantID[:8], "SMTP Test Co",
	); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if err := pgtenant.WithTenantTx(ctx, pool, tenantID, "", func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx,
			`INSERT INTO auth.users (id, tenant_id, email, password_hash, full_name) VALUES ($1, $2, $3, $4, $5)`,
			recipientID, tenantID, recipientEmail, "hash", "Alice",
		)
		return err
	}); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	buildMux := func(t *testing.T, offerTLS bool) (http.Handler, *fakeSMTPServer) {
		t.Helper()
		fake := newFakeSMTPServer(t, offerTLS)
		h, err := notification.Build(notification.Deps{
			Pool:     pool,
			Verifier: smtpTestVerifier{tenantID: tenantID, userID: recipientID},
			Sender:   mailer.New(fake.mailerConfig(true)),
		})
		if err != nil {
			t.Fatalf("notification.Build: %v", err)
		}
		mux := http.NewServeMux()
		h.Register(mux)
		return mux, fake
	}

	t.Run("STARTTLS succeeds and persists SENT", func(t *testing.T) {
		mux, fake := buildMux(t, true)
		body := `{"recipient_id":"` + recipientID + `","channels":["EMAIL"],"template_key":"leave.approved","subject":"Approved","body":"Your leave is approved"}`

		rec := do(mux, http.MethodPost, "/api/v1/notifications", "tok", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST status = %d, want 201: %s", rec.Code, rec.Body.String())
		}

		var postEnv env
		if err := json.Unmarshal(rec.Body.Bytes(), &postEnv); err != nil {
			t.Fatalf("decode POST response: %v", err)
		}
		var postData struct {
			Receipts []struct {
				NotificationID string `json:"notification_id"`
				Channel        string `json:"channel"`
				Status         string `json:"status"`
			} `json:"receipts"`
		}
		if err := json.Unmarshal(postEnv.Data, &postData); err != nil {
			t.Fatalf("decode receipts: %v", err)
		}
		if len(postData.Receipts) != 1 || postData.Receipts[0].Status != "SENT" {
			t.Fatalf("receipts = %+v, want 1 SENT receipt", postData.Receipts)
		}
		if !<-fake.secure {
			t.Fatal("expected email to be sent over STARTTLS")
		}
		rawMsg := <-fake.data
		if !strings.Contains(rawMsg, "To: "+recipientEmail) {
			t.Fatalf("SMTP message missing recipient %q:\n%s", recipientEmail, rawMsg)
		}

		getRec := do(mux, http.MethodGet, "/api/v1/notifications/"+postData.Receipts[0].NotificationID, "tok", "")
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want 200: %s", getRec.Code, getRec.Body.String())
		}
		var getEnv env
		if err := json.Unmarshal(getRec.Body.Bytes(), &getEnv); err != nil {
			t.Fatalf("decode GET response: %v", err)
		}
		var statusData struct {
			Status        string  `json:"status"`
			DeliveryError *string `json:"delivery_error"`
		}
		if err := json.Unmarshal(getEnv.Data, &statusData); err != nil {
			t.Fatalf("decode delivery status: %v", err)
		}
		if statusData.Status != "SENT" {
			t.Fatalf("GET status = %q, want SENT", statusData.Status)
		}
	})

	t.Run("missing STARTTLS with RequireTLS persists FAILED", func(t *testing.T) {
		mux, _ := buildMux(t, false)
		body := `{"recipient_id":"` + recipientID + `","channels":["EMAIL"],"template_key":"leave.approved","subject":"Approved","body":"Your leave is approved"}`

		rec := do(mux, http.MethodPost, "/api/v1/notifications", "tok", body)
		if rec.Code != http.StatusCreated {
			t.Fatalf("POST status = %d, want 201: %s", rec.Code, rec.Body.String())
		}

		var postEnv env
		if err := json.Unmarshal(rec.Body.Bytes(), &postEnv); err != nil {
			t.Fatalf("decode POST response: %v", err)
		}
		var postData struct {
			Receipts []struct {
				NotificationID string `json:"notification_id"`
				Status         string `json:"status"`
			} `json:"receipts"`
		}
		if err := json.Unmarshal(postEnv.Data, &postData); err != nil {
			t.Fatalf("decode receipts: %v", err)
		}
		if len(postData.Receipts) != 1 || postData.Receipts[0].Status != "FAILED" {
			t.Fatalf("receipts = %+v, want 1 FAILED receipt", postData.Receipts)
		}

		getRec := do(mux, http.MethodGet, "/api/v1/notifications/"+postData.Receipts[0].NotificationID, "tok", "")
		if getRec.Code != http.StatusOK {
			t.Fatalf("GET status = %d, want 200: %s", getRec.Code, getRec.Body.String())
		}
		var getEnv env
		if err := json.Unmarshal(getRec.Body.Bytes(), &getEnv); err != nil {
			t.Fatalf("decode GET response: %v", err)
		}
		var statusData struct {
			Status        string  `json:"status"`
			DeliveryError *string `json:"delivery_error"`
		}
		if err := json.Unmarshal(getEnv.Data, &statusData); err != nil {
			t.Fatalf("decode delivery status: %v", err)
		}
		if statusData.Status != "FAILED" {
			t.Fatalf("GET status = %q, want FAILED", statusData.Status)
		}
		if statusData.DeliveryError == nil || !strings.Contains(*statusData.DeliveryError, "STARTTLS") {
			t.Fatalf("delivery_error = %v, want substring STARTTLS", statusData.DeliveryError)
		}
	})
}
