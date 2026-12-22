package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Briyantama/stery-kit/go/objstore"
	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Briyantama/HRIS-Stery/internal/config"
	"github.com/Briyantama/HRIS-Stery/internal/testdb"
)

// TestLoginLifecycle exercises registration, login, authenticated access, refresh rotation/replay
// protection, and logout end to end through the real HTTP mux, Postgres and in-memory Redis.
func TestLoginLifecycle(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, testdb.NewMigratedURL(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	rdb := redis.NewClient(&redis.Options{Addr: miniredis.RunT(t).Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		AuthPrivateKeyPEM: pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}),
		AuthPublicKeyPEM:  pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}),
		AccessTokenHours:  1,
		RefreshTokenDays:  1,
	}

	handlers, _, err := build(cfg, pool, rdb, objstore.NewMemory())
	if err != nil {
		t.Fatal(err)
	}
	mux := newMux(handlers...)

	call := func(method, path, body, bearer string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if bearer != "" {
			req.Header.Set("Authorization", "Bearer "+bearer)
		}
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}

	const (
		slug     = "acme-corp"
		email    = "admin@acme.test"
		password = "Str0ng!Password1"
	)

	// 1. Register tenant + admin user.
	regRec := call(http.MethodPost, "/api/v1/auth/register",
		`{"company_name":"Acme Corp","tenant_slug":"`+slug+`","admin_email":"`+email+`","admin_password":"`+password+`","admin_name":"Acme Admin"}`,
		"")
	if regRec.Code != http.StatusCreated {
		t.Fatalf("register = %d %s, want 201", regRec.Code, regRec.Body)
	}
	reg := decodeEnvelope[struct {
		TenantID string `json:"tenant_id"`
		UserID   string `json:"user_id"`
		Email    string `json:"email"`
	}](t, regRec)
	if reg.TenantID == "" || reg.UserID == "" || reg.Email != email {
		t.Fatalf("unexpected register payload: %+v", reg)
	}

	// 2. Login with wrong password -> 401.
	badRec := call(http.MethodPost, "/api/v1/auth/login",
		`{"email":"`+email+`","password":"wrong-password","tenant_slug":"`+slug+`"}`,
		"")
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("login with wrong password = %d %s, want 401", badRec.Code, badRec.Body)
	}

	// 3. Login with valid credentials -> 200 with access_token, refresh_token and claims.
	loginRec := call(http.MethodPost, "/api/v1/auth/login",
		`{"email":"`+email+`","password":"`+password+`","tenant_slug":"`+slug+`"}`,
		"")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("login = %d %s, want 200", loginRec.Code, loginRec.Body)
	}
	login := decodeEnvelope[struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		Claims       struct {
			UserID   string   `json:"user_id"`
			TenantID string   `json:"tenant_id"`
			Email    string   `json:"email"`
			Roles    []string `json:"roles"`
		} `json:"claims"`
	}](t, loginRec)
	if login.AccessToken == "" || login.RefreshToken == "" {
		t.Fatalf("login missing tokens: %+v", login)
	}
	if login.Claims.UserID != reg.UserID || login.Claims.TenantID != reg.TenantID || login.Claims.Email != email || !slices.Contains(login.Claims.Roles, "hr_admin") {
		t.Fatalf("unexpected login claims: %+v", login.Claims)
	}

	// 4. Protected route without token -> 401; with Bearer token -> 200.
	if rec := call(http.MethodGet, "/api/v1/employees", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("GET /api/v1/employees without token = %d %s, want 401", rec.Code, rec.Body)
	}
	if rec := call(http.MethodGet, "/api/v1/employees", "", login.AccessToken); rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/employees with token = %d %s, want 200", rec.Code, rec.Body)
	}

	// 5. Refresh rotates tokens; replaying the consumed refresh token -> 401.
	refreshRec := call(http.MethodPost, "/api/v1/auth/refresh",
		`{"refresh_token":"`+login.RefreshToken+`"}`,
		"")
	if refreshRec.Code != http.StatusOK {
		t.Fatalf("refresh = %d %s, want 200", refreshRec.Code, refreshRec.Body)
	}
	refreshed := decodeEnvelope[struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
	}](t, refreshRec)
	if refreshed.AccessToken == "" || refreshed.RefreshToken == "" || refreshed.RefreshToken == login.RefreshToken {
		t.Fatalf("refresh did not rotate tokens: got %+v (old refresh %q)", refreshed, login.RefreshToken)
	}
	if rec := call(http.MethodPost, "/api/v1/auth/refresh", `{"refresh_token":"`+login.RefreshToken+`"}`, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("replayed refresh token = %d %s, want 401", rec.Code, rec.Body)
	}

	// 6. Logout with valid Bearer token + active refresh token -> 200.
	logoutRec := call(http.MethodPost, "/api/v1/auth/logout",
		`{"refresh_token":"`+refreshed.RefreshToken+`"}`,
		refreshed.AccessToken)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("logout = %d %s, want 200", logoutRec.Code, logoutRec.Body)
	}
}

func decodeEnvelope[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var env struct {
		Success bool `json:"success"`
		Data    T    `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("decode response %q: %v", rec.Body.String(), err)
	}
	if !env.Success {
		t.Fatalf("expected success envelope, got %s", rec.Body.String())
	}
	return env.Data
}
