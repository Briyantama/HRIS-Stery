package mailer_test

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Briyantama/HRIS-Stery/services/notification/infrastructure/mailer"
)

// fakeSMTP is a one-connection server. offerTLS adds STARTTLS to EHLO; the sent transcript (after
// STARTTLS) is delivered on lines.
type fakeSMTP struct {
	addr   net.Addr
	pool   *x509.CertPool
	secure chan bool   // whether DATA arrived over TLS
	data   chan string // the DATA payload
}

func newFakeSMTP(t *testing.T, offerTLS bool) *fakeSMTP {
	t.Helper()
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fake"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")}, IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	f := &fakeSMTP{addr: ln.Addr(), pool: pool, secure: make(chan bool, 1), data: make(chan string, 1)}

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

func (f *fakeSMTP) cfg(requireTLS bool) mailer.Config {
	port, _ := strconv.Atoi(strings.Split(f.addr.String(), ":")[1])
	return mailer.Config{Host: "127.0.0.1", Port: port, FromEmail: "no-reply@example.com", FromName: "HRIS", RequireTLS: requireTLS, RootCAs: f.pool}
}

func TestSender_sendsOverSTARTTLS(t *testing.T) {
	f := newFakeSMTP(t, true)

	err := mailer.New(f.cfg(true)).Send(context.Background(), "ann@example.com", "Hello", "line1\nline2")

	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if !<-f.secure {
		t.Error("message was sent in plaintext; want it after STARTTLS")
	}
	got := <-f.data
	for _, want := range []string{"To: ann@example.com", "Subject: Hello", "line1\r\nline2"} {
		if !strings.Contains(got, want) {
			t.Errorf("message lacks %q:\n%s", want, got)
		}
	}
}

func TestSender_refusesPlaintextWhenTLSRequired(t *testing.T) {
	f := newFakeSMTP(t, false)

	err := mailer.New(f.cfg(true)).Send(context.Background(), "ann@example.com", "s", "b")

	if !errors.Is(err, mailer.ErrSTARTTLSUnsupported) {
		t.Fatalf("err = %v, want ErrSTARTTLSUnsupported", err)
	}
}

func TestSender_allowsPlaintextWhenTLSNotRequired(t *testing.T) {
	f := newFakeSMTP(t, false)

	if err := mailer.New(f.cfg(false)).Send(context.Background(), "ann@example.com", "s", "b"); err != nil {
		t.Fatalf("send: %v", err)
	}
	if <-f.secure {
		t.Error("expected plaintext delivery")
	}
}

func TestSender_rejectsBadRecipientsAndHeaderInjection(t *testing.T) {
	s := mailer.New(mailer.Config{Host: "127.0.0.1", Port: 1, FromEmail: "a@example.com", RequireTLS: true})
	for _, c := range []struct{ name, to, subject string }{
		{"not an address", "nope", "s"},
		{"subject line break", "ann@example.com", "hi\r\nBcc: evil@example.com"},
	} {
		if err := s.Send(context.Background(), c.to, c.subject, "b"); err == nil {
			t.Errorf("%s: want error", c.name)
		}
	}
}
