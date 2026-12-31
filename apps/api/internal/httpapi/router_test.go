package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/marceltawamba/crypto-trust/apps/api/internal/store"
)

func newTestRouter() http.Handler {
	return NewRouter(Config{
		Store:       store.NewMemorySandboxStore(),
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		SandboxMode: true,
	})
}

func TestHealthEndpoint(t *testing.T) {
	r := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if body["zero_custody_guardrail"] != "active" {
		t.Fatalf("expected active guardrail, got %v", body["zero_custody_guardrail"])
	}
}

func TestCrossTenantIsolation(t *testing.T) {
	r := newTestRouter()

	// Harbor Trust & Fiduciary owns cccc2222-2222-4222-8222-000000000001
	harborCaseID := "cccc2222-2222-4222-8222-000000000001"

	// Apex trying to read Harbor's trust case MUST get 404.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+harborCaseID, nil)
	req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant read status = %d, want 404", rec.Code)
	}

	// Harbor reading its own trust case MUST get 200.
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+harborCaseID, nil)
	req2.Header.Set("X-Sandbox-Firm", "harbor-trust-fiduciary")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("same-tenant read status = %d, want 200", rec2.Code)
	}
}

func TestRBACBlocksClientCreatingTrustCase(t *testing.T) {
	r := newTestRouter()
	body := `{"trust_name":"Unauthorized Client Trust","governing_state":"TX"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	req.Header.Set("X-Sandbox-Role", "client")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
}

func TestSecretScannerBlocksSeedPhraseOnCreateCase(t *testing.T) {
	r := newTestRouter()
	body := `{"trust_name":"abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about","governing_state":"TX"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
}

func TestCreateTrustCaseAppendsAuditLog(t *testing.T) {
	r := newTestRouter()
	body := `{"trust_name":"The Delgado Revocable Trust","governing_state":"tx","key_topology":"grantor_majority_2_of_3"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201 (body=%s)", rec.Code, rec.Body.String())
	}

	var created struct {
		ID             string `json:"id"`
		GoverningState string `json:"governing_state"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode created: %v", err)
	}
	if created.GoverningState != "TX" {
		t.Fatalf("governing_state = %q, want TX", created.GoverningState)
	}

	auditReq := httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs?limit=5", nil)
	auditReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	auditRec := httptest.NewRecorder()
	r.ServeHTTP(auditRec, auditReq)
	if auditRec.Code != http.StatusOK {
		t.Fatalf("audit status = %d, want 200", auditRec.Code)
	}
	var auditResp struct {
		AuditLogs []struct {
			Action      string `json:"action"`
			TrustCaseID string `json:"trust_case_id"`
		} `json:"audit_logs"`
	}
	if err := json.Unmarshal(auditRec.Body.Bytes(), &auditResp); err != nil {
		t.Fatalf("decode audits: %v", err)
	}
	found := false
	for _, l := range auditResp.AuditLogs {
		if l.Action == "trust_case.created" && l.TrustCaseID == created.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected trust_case.created audit log for case %s", created.ID)
	}
}

func TestFailClosedWithoutSandboxMode(t *testing.T) {
	r := NewRouter(Config{
		Store:       store.NewMemorySandboxStore(),
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		SandboxMode: false,
	})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 when sandbox disabled without token", rec.Code)
	}
}
