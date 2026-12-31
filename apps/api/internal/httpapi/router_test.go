package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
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

const validEnvelopeJSON = `{"v":1,"alg":"AES-256-GCM","kdf":"PBKDF2-SHA256","iterations":600000,"salt":"a1B2c3D4e5F6g7H8i9J0kA==","iv":"dT5wY1zH3jF6mN8p","ciphertext":"U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQ="}`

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
	harborCaseID := "cccc2222-2222-4222-8222-000000000001"

	req := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+harborCaseID, nil)
	req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant read status = %d, want 404", rec.Code)
	}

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

func TestTrustCaseStatusTransitions(t *testing.T) {
	r := newTestRouter()

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases", bytes.NewBufferString(
		`{"trust_name":"The Transition Test Trust","governing_state":"WY"}`,
	))
	createReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create failed: %d %s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)

	// Invalid jump draft -> active MUST fail with 422.
	badReq := httptest.NewRequest(http.MethodPatch, "/api/v1/trust-cases/"+created.ID+"/status", bytes.NewBufferString(`{"status":"active"}`))
	badReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("draft->active status = %d, want 422", badRec.Code)
	}

	// Valid transition draft -> onboarding MUST succeed with 200.
	okReq := httptest.NewRequest(http.MethodPatch, "/api/v1/trust-cases/"+created.ID+"/status", bytes.NewBufferString(`{"status":"onboarding"}`))
	okReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	okRec := httptest.NewRecorder()
	r.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("draft->onboarding status = %d, want 200 (%s)", okRec.Code, okRec.Body.String())
	}
}

func TestMagicLinkInvitationLifecycleAndNoHashLeak(t *testing.T) {
	r := newTestRouter()
	caseID := "cccc1111-1111-4111-8111-000000000003" // Chen case (onboarding)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+caseID+"/invitations", bytes.NewBufferString(
		`{"email":"sarah.heir@example.com","role":"successor"}`,
	))
	req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create invite = %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "token_hash") {
		t.Fatalf("response must never leak token_hash: %s", rec.Body.String())
	}

	var invResp struct {
		InviteToken string `json:"invite_token"`
		InviteURL   string `json:"invite_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &invResp); err != nil {
		t.Fatalf("decode invite: %v", err)
	}
	if invResp.InviteToken == "" || !strings.HasPrefix(invResp.InviteURL, "/invite/") {
		t.Fatalf("unexpected invite response: %+v", invResp)
	}

	// Public preview without firm headers.
	prevReq := httptest.NewRequest(http.MethodGet, "/api/v1/invitations/"+invResp.InviteToken, nil)
	prevRec := httptest.NewRecorder()
	r.ServeHTTP(prevRec, prevReq)
	if prevRec.Code != http.StatusOK {
		t.Fatalf("preview = %d, want 200 (%s)", prevRec.Code, prevRec.Body.String())
	}

	// Accept once -> 200.
	accReq := httptest.NewRequest(http.MethodPost, "/api/v1/invitations/"+invResp.InviteToken+"/accept", bytes.NewBufferString(`{"full_name":"Sarah Heir"}`))
	accRec := httptest.NewRecorder()
	r.ServeHTTP(accRec, accReq)
	if accRec.Code != http.StatusOK {
		t.Fatalf("accept = %d, want 200 (%s)", accRec.Code, accRec.Body.String())
	}

	// Replay accept -> 410 Gone.
	replayReq := httptest.NewRequest(http.MethodPost, "/api/v1/invitations/"+invResp.InviteToken+"/accept", bytes.NewBufferString(`{"full_name":"Sarah Replay"}`))
	replayRec := httptest.NewRecorder()
	r.ServeHTTP(replayRec, replayReq)
	if replayRec.Code != http.StatusGone {
		t.Fatalf("replay accept = %d, want 410", replayRec.Code)
	}
}

func TestAssetInventoryAddDeleteAndTenantIsolation(t *testing.T) {
	r := newTestRouter()
	apexCaseID := "cccc1111-1111-4111-8111-000000000001"
	harborCaseID := "cccc2222-2222-4222-8222-000000000001"

	// Cross-tenant add MUST fail with 404.
	badTenantReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+harborCaseID+"/assets", bytes.NewBufferString(
		`{"asset_category":"exchange_account","institution_or_label":"Kraken"}`,
	))
	badTenantReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	badTenantRec := httptest.NewRecorder()
	r.ServeHTTP(badTenantRec, badTenantReq)
	if badTenantRec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant asset add = %d, want 404", badTenantRec.Code)
	}

	// Malformed encrypted_notes MUST fail with 422.
	badEnvReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+apexCaseID+"/assets", bytes.NewBufferString(
		`{"asset_category":"exchange_account","institution_or_label":"Kraken","encrypted_notes":{"v":1,"alg":"AES-256-GCM","kdf":"PBKDF2-SHA256","iterations":100,"salt":"bad","iv":"bad","ciphertext":"bad"}}`,
	))
	badEnvReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	badEnvRec := httptest.NewRecorder()
	r.ServeHTTP(badEnvRec, badEnvReq)
	if badEnvRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("bad envelope = %d, want 422", badEnvRec.Code)
	}

	// Valid add with client-side encrypted notes -> 201.
	addReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+apexCaseID+"/assets", bytes.NewBufferString(
		`{"asset_category":"exchange_account","institution_or_label":"Kraken Pro","public_identifier":"acct_••••_1044","network_hint":"Ethereum","encrypted_notes":`+validEnvelopeJSON+`}`,
	))
	addReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	addRec := httptest.NewRecorder()
	r.ServeHTTP(addRec, addReq)
	if addRec.Code != http.StatusCreated {
		t.Fatalf("add asset = %d, want 201 (%s)", addRec.Code, addRec.Body.String())
	}
	var added struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(addRec.Body.Bytes(), &added)

	// Delete -> 204.
	delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/trust-cases/"+apexCaseID+"/assets/"+added.ID, nil)
	delReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	delRec := httptest.NewRecorder()
	r.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusNoContent {
		t.Fatalf("delete asset = %d, want 204", delRec.Code)
	}
}

func TestUpdateSignerEncryptedHint(t *testing.T) {
	r := newTestRouter()
	caseID := "cccc1111-1111-4111-8111-000000000001"
	signerID := "eeee1111-1111-4111-8111-000000000001"

	// Plaintext location_hint key MUST be rejected by secret scanner (422 ZERO_CUSTODY_VIOLATION).
	plainReq := httptest.NewRequest(http.MethodPut, "/api/v1/trust-cases/"+caseID+"/signers/"+signerID+"/encrypted-hint", bytes.NewBufferString(
		`{"location_hint":"Safe deposit box 12"}`,
	))
	plainReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	plainRec := httptest.NewRecorder()
	r.ServeHTTP(plainRec, plainReq)
	if plainRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("plaintext hint = %d, want 422", plainRec.Code)
	}

	// Malformed envelope MUST fail with 422.
	badReq := httptest.NewRequest(http.MethodPut, "/api/v1/trust-cases/"+caseID+"/signers/"+signerID+"/encrypted-hint", bytes.NewBufferString(
		`{"encrypted_location_hint":{"v":1,"alg":"AES-128-CBC","kdf":"PBKDF2-SHA256","iterations":600000,"salt":"a1B2c3D4e5F6g7H8i9J0kA==","iv":"dT5wY1zH3jF6mN8p","ciphertext":"U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQ="}}`,
	))
	badReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid envelope = %d, want 422", badRec.Code)
	}

	// Valid AES-256-GCM envelope -> 200.
	okReq := httptest.NewRequest(http.MethodPut, "/api/v1/trust-cases/"+caseID+"/signers/"+signerID+"/encrypted-hint", bytes.NewBufferString(
		`{"encrypted_location_hint":`+validEnvelopeJSON+`}`,
	))
	okReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	okRec := httptest.NewRecorder()
	r.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("valid envelope = %d, want 200 (%s)", okRec.Code, okRec.Body.String())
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
