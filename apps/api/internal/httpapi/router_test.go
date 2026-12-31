package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/billing"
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

func TestPhase3EIP191FlowDeployAndBalance(t *testing.T) {
	r := newTestRouter()

	// 1. Create fresh trust case.
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases", bytes.NewBufferString(
		`{"trust_name":"The Phase 3 Crypto Safe Trust","governing_state":"TX","key_topology":"grantor_majority_2_of_3"}`,
	))
	createReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	createRec := httptest.NewRecorder()
	r.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create case = %d %s", createRec.Code, createRec.Body.String())
	}
	var tc struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &tc)

	roles := []string{"grantor_primary", "grantor_backup", "successor_trustee"}
	badKey, _ := crypto.GenerateKey()

	for i, role := range roles {
		key, err := crypto.GenerateKey()
		if err != nil {
			t.Fatalf("generate key %d: %v", i, err)
		}
		addr := crypto.PubkeyToAddress(key.PublicKey).Hex()

		// Issue challenge.
		chReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+tc.ID+"/signers/challenge", bytes.NewBufferString(
			`{"signer_role":"`+role+`","signer_type":"hardware_wallet","wallet_address":"`+addr+`","hardware_label":"Test Device","chain_id":84532}`,
		))
		chReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
		chRec := httptest.NewRecorder()
		r.ServeHTTP(chRec, chReq)
		if chRec.Code != http.StatusCreated {
			t.Fatalf("challenge %s = %d %s", role, chRec.Code, chRec.Body.String())
		}
		var chResp struct {
			Signer struct {
				ID string `json:"id"`
			} `json:"signer"`
			ChallengeMessage string `json:"challenge_message"`
		}
		_ = json.Unmarshal(chRec.Body.Bytes(), &chResp)

		hash := accounts.TextHash([]byte(chResp.ChallengeMessage))

		// Wrong signer MUST fail with 422.
		if i == 0 {
			badSig, _ := crypto.Sign(hash, badKey)
			badSig[64] += 27
			badReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+tc.ID+"/signers/"+chResp.Signer.ID+"/verify", bytes.NewBufferString(
				`{"signature":"0x`+hex.EncodeToString(badSig)+`"}`,
			))
			badReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
			badRec := httptest.NewRecorder()
			r.ServeHTTP(badRec, badReq)
			if badRec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("wrong signer = %d, want 422", badRec.Code)
			}
		}

		// Valid signature MUST succeed with 200.
		sig, _ := crypto.Sign(hash, key)
		sig[64] += 27
		sigHex := "0x" + hex.EncodeToString(sig)
		verReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+tc.ID+"/signers/"+chResp.Signer.ID+"/verify", bytes.NewBufferString(
			`{"signature":"`+sigHex+`"}`,
		))
		verReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
		verRec := httptest.NewRecorder()
		r.ServeHTTP(verRec, verReq)
		if verRec.Code != http.StatusOK {
			t.Fatalf("verify %s = %d %s", role, verRec.Code, verRec.Body.String())
		}

		// Replaying consumed signature MUST fail with 422 (challenge_missing).
		if i == 0 {
			repReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+tc.ID+"/signers/"+chResp.Signer.ID+"/verify", bytes.NewBufferString(
				`{"signature":"`+sigHex+`"}`,
			))
			repReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
			repRec := httptest.NewRecorder()
			r.ServeHTTP(repRec, repReq)
			if repRec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("replay verify = %d, want 422", repRec.Code)
			}
		}

		// Attempting deploy before all 3 signers are verified MUST fail with 422.
		if i == 1 {
			earlyReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+tc.ID+"/vaults/deploy", bytes.NewBufferString(
				`{"chain_id":84532,"vault_address":"0x8888888888888888888888888888888888888888","safe_version":"1.4.1","deployment_tx_hash":"0x1111111111111111111111111111111111111111111111111111111111111111","threshold":2}`,
			))
			earlyReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
			earlyRec := httptest.NewRecorder()
			r.ServeHTTP(earlyRec, earlyReq)
			if earlyRec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("early deploy = %d, want 422", earlyRec.Code)
			}
		}
	}

	// Deploy after all 3 signers verified -> 200.
	depReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+tc.ID+"/vaults/deploy", bytes.NewBufferString(
		`{"chain_id":84532,"vault_address":"0x8888888888888888888888888888888888888888","safe_version":"1.4.1","deployment_tx_hash":"0x1111111111111111111111111111111111111111111111111111111111111111","threshold":2}`,
	))
	depReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	depRec := httptest.NewRecorder()
	r.ServeHTTP(depRec, depReq)
	if depRec.Code != http.StatusOK {
		t.Fatalf("deploy = %d %s", depRec.Code, depRec.Body.String())
	}
	var deployed struct {
		ID         string `json:"id"`
		IsVerified bool   `json:"is_verified"`
	}
	_ = json.Unmarshal(depRec.Body.Bytes(), &deployed)
	if !deployed.IsVerified {
		t.Fatal("expected deployed vault is_verified=true")
	}

	// Read-only balance check (same tenant -> 200).
	balReq := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+tc.ID+"/vaults/"+deployed.ID+"/balance", nil)
	balReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	balRec := httptest.NewRecorder()
	r.ServeHTTP(balRec, balReq)
	if balRec.Code != http.StatusOK {
		t.Fatalf("balance = %d %s", balRec.Code, balRec.Body.String())
	}

	// Cross-tenant balance check -> 404.
	xBalReq := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+tc.ID+"/vaults/"+deployed.ID+"/balance", nil)
	xBalReq.Header.Set("X-Sandbox-Firm", "harbor-trust-fiduciary")
	xBalRec := httptest.NewRecorder()
	r.ServeHTTP(xBalRec, xBalReq)
	if xBalRec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant balance = %d, want 404", xBalRec.Code)
	}
}

func TestCannotManuallyActivateCaseWithoutVerifiedVault(t *testing.T) {
	r := newTestRouter()
	okonkwoCaseID := "cccc1111-1111-4111-8111-000000000002" // vault_pending, is_verified=false
	vanceCaseID := "cccc1111-1111-4111-8111-000000000001"   // active, is_verified=true

	// Attempting manual activation on unverified vault MUST fail closed with 422.
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/trust-cases/"+okonkwoCaseID+"/status", bytes.NewBufferString(`{"status":"active"}`))
	req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("unverified activate status = %d, want 422 (%s)", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "vault_not_verified") {
		t.Fatalf("expected vault_not_verified error, got %s", rec.Body.String())
	}

	// Vance (verified vault) can cycle active -> check_in_due -> active.
	r1 := httptest.NewRequest(http.MethodPatch, "/api/v1/trust-cases/"+vanceCaseID+"/status", bytes.NewBufferString(`{"status":"check_in_due"}`))
	r1.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, r1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("active->check_in_due = %d, want 200", rec1.Code)
	}

	r2 := httptest.NewRequest(http.MethodPatch, "/api/v1/trust-cases/"+vanceCaseID+"/status", bytes.NewBufferString(`{"status":"active"}`))
	r2.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, r2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("check_in_due->active on verified vault = %d, want 200 (%s)", rec2.Code, rec2.Body.String())
	}
}

func TestStateMachineLockoutsAndConservation(t *testing.T) {
	r := newTestRouter()
	apexVanceID := "cccc1111-1111-4111-8111-000000000001"
	apexVanceSignerID := "eeee1111-1111-4111-8111-000000000001"
	apexOkonkwoID := "cccc1111-1111-4111-8111-000000000002"
	apexChenID := "cccc1111-1111-4111-8111-000000000003"

	doReq := func(method, path, body, firm string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Sandbox-Firm", firm)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. Cross-screen conservation across both seeded firms.
	for _, firm := range []string{"apex-estate-counsel", "harbor-trust-fiduciary"} {
		listRec := doReq(http.MethodGet, "/api/v1/trust-cases", "", firm)
		if listRec.Code != http.StatusOK {
			t.Fatalf("list %s = %d", firm, listRec.Code)
		}
		var listResp struct {
			TrustCases []struct {
				ID              string `json:"id"`
				Status          string `json:"status"`
				VerifiedSigners int    `json:"verified_signers"`
			} `json:"trust_cases"`
		}
		_ = json.Unmarshal(listRec.Body.Bytes(), &listResp)
		for _, tc := range listResp.TrustCases {
			detRec := doReq(http.MethodGet, "/api/v1/trust-cases/"+tc.ID, "", firm)
			if detRec.Code != http.StatusOK {
				t.Fatalf("detail %s/%s = %d", firm, tc.ID, detRec.Code)
			}
			var detResp struct {
				Vaults []struct {
					IsVerified bool `json:"is_verified"`
				} `json:"vaults"`
				Signers []struct {
					VerifiedAt *string `json:"verified_at"`
				} `json:"signers"`
			}
			_ = json.Unmarshal(detRec.Body.Bytes(), &detResp)
			actualVerified := 0
			for _, sg := range detResp.Signers {
				if sg.VerifiedAt != nil {
					actualVerified++
				}
			}
			if tc.VerifiedSigners != actualVerified {
				t.Fatalf("conservation mismatch %s/%s: list=%d detail=%d", firm, tc.ID, tc.VerifiedSigners, actualVerified)
			}
			if tc.Status == "active" {
				hasV := false
				for _, v := range detResp.Vaults {
					if v.IsVerified {
						hasV = true
					}
				}
				if !hasV {
					t.Fatalf("active case %s/%s lacks verified vault", firm, tc.ID)
				}
			}
		}
	}

	// 2. onboarding -> vault_pending with 0 signers returns 422 signers_required.
	rec := doReq(http.MethodPatch, "/api/v1/trust-cases/"+apexChenID+"/status", `{"status":"vault_pending"}`, "apex-estate-counsel")
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "signers_required") {
		t.Fatalf("chen onboarding->vault_pending = %d %s, want 422 signers_required", rec.Code, rec.Body.String())
	}

	// 3. Duplicate wallet address across different signer roles returns 409 duplicate_signer_address.
	rec = doReq(http.MethodPost, "/api/v1/trust-cases/"+apexOkonkwoID+"/signers/challenge",
		`{"signer_role":"successor_trustee","signer_type":"hardware_wallet","wallet_address":"0x1111111111111111111111111111111111111111"}`,
		"apex-estate-counsel")
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "duplicate_signer_address") {
		t.Fatalf("dup signer = %d %s, want 409 duplicate_signer_address", rec.Code, rec.Body.String())
	}

	// 4. Already-verified vault (Vance) rejects signer challenge and redeploy with 409.
	rec = doReq(http.MethodPost, "/api/v1/trust-cases/"+apexVanceID+"/signers/challenge",
		`{"signer_role":"grantor_primary","signer_type":"hardware_wallet","wallet_address":"0xA1B2c3D4e5F60718293A4b5C6d7E8f9012345678"}`,
		"apex-estate-counsel")
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "vault_already_deployed") {
		t.Fatalf("vance challenge = %d %s, want 409 vault_already_deployed", rec.Code, rec.Body.String())
	}
	rec = doReq(http.MethodPost, "/api/v1/trust-cases/"+apexVanceID+"/vaults/deploy",
		`{"chain_id":84532,"vault_address":"0x71C7656EC7ab88b098defB751B7401B5f6d8976F","safe_version":"1.4.1","deployment_tx_hash":"0x1111111111111111111111111111111111111111111111111111111111111111","threshold":2}`,
		"apex-estate-counsel")
	if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "vault_already_deployed") {
		t.Fatalf("vance redeploy = %d %s, want 409 vault_already_deployed", rec.Code, rec.Body.String())
	}

	// 5. Triggered case (Vance) freezes invites, asset deletion, challenge, and deploy.
	rec = doReq(http.MethodPatch, "/api/v1/trust-cases/"+apexVanceID+"/status", `{"status":"triggered"}`, "apex-estate-counsel")
	if rec.Code != http.StatusOK {
		t.Fatalf("vance -> triggered = %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(http.MethodPost, "/api/v1/trust-cases/"+apexVanceID+"/invitations", `{"email":"x@example.com","role":"advisor"}`, "apex-estate-counsel")
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "case_locked") {
		t.Fatalf("triggered invite = %d %s, want 422 case_locked", rec.Code, rec.Body.String())
	}
	rec = doReq(http.MethodPost, "/api/v1/trust-cases/"+apexVanceID+"/signers/challenge",
		`{"signer_role":"grantor_primary","signer_type":"hardware_wallet","wallet_address":"0xA1B2c3D4e5F60718293A4b5C6d7E8f9012345678"}`,
		"apex-estate-counsel")
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "case_locked") {
		t.Fatalf("triggered challenge = %d %s, want 422 case_locked", rec.Code, rec.Body.String())
	}

	// 6. Archived case freezes invites, asset add, and encrypted hint updates.
	rec = doReq(http.MethodPatch, "/api/v1/trust-cases/"+apexVanceID+"/status", `{"status":"archived"}`, "apex-estate-counsel")
	if rec.Code != http.StatusOK {
		t.Fatalf("vance -> archived = %d %s", rec.Code, rec.Body.String())
	}
	rec = doReq(http.MethodPost, "/api/v1/trust-cases/"+apexVanceID+"/assets", `{"asset_category":"exchange_account","institution_or_label":"Kraken"}`, "apex-estate-counsel")
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "case_locked") {
		t.Fatalf("archived asset add = %d %s, want 422 case_locked", rec.Code, rec.Body.String())
	}
	rec = doReq(http.MethodPut, "/api/v1/trust-cases/"+apexVanceID+"/signers/"+apexVanceSignerID+"/encrypted-hint",
		`{"encrypted_location_hint":`+validEnvelopeJSON+`}`, "apex-estate-counsel")
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "case_locked") {
		t.Fatalf("archived hint update = %d %s, want 422 case_locked", rec.Code, rec.Body.String())
	}
}

func TestPhase4DocumentGenerationDownloadAndVerify(t *testing.T) {
	r := newTestRouter()
	okonkwoCaseID := "cccc1111-1111-4111-8111-000000000002"
	vanceCaseID := "cccc1111-1111-4111-8111-000000000001"

	// 1. Client role cannot generate legal exhibits (403).
	cReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+vanceCaseID+"/documents/generate", bytes.NewBufferString(`{"doc_type":"digital_asset_schedule"}`))
	cReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	cReq.Header.Set("X-Sandbox-Role", "client")
	cRec := httptest.NewRecorder()
	r.ServeHTTP(cRec, cReq)
	if cRec.Code != http.StatusForbidden {
		t.Fatalf("client generate = %d, want 403", cRec.Code)
	}

	// 2. Generate v1 and v2 on Okonkwo (provisional draft).
	var docV2 struct {
		ID         string `json:"id"`
		Version    int    `json:"version"`
		SHA256Hash string `json:"sha256_hash"`
	}
	for wantVer := 1; wantVer <= 2; wantVer++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+okonkwoCaseID+"/documents/generate", bytes.NewBufferString(`{"doc_type":"digital_asset_schedule"}`))
		req.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("generate v%d = %d %s", wantVer, rec.Code, rec.Body.String())
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &docV2); err != nil {
			t.Fatalf("decode doc: %v", err)
		}
		if docV2.Version != wantVer {
			t.Fatalf("version = %d, want %d", docV2.Version, wantVer)
		}
	}

	// 3. Download v2 PDF and assert exact SHA-256 + %PDF- header + X-Document-SHA256.
	dlReq := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+okonkwoCaseID+"/documents/"+docV2.ID+"/download", nil)
	dlReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	dlRec := httptest.NewRecorder()
	r.ServeHTTP(dlRec, dlReq)
	if dlRec.Code != http.StatusOK {
		t.Fatalf("download = %d %s", dlRec.Code, dlRec.Body.String())
	}
	if ct := dlRec.Header().Get("Content-Type"); ct != "application/pdf" {
		t.Fatalf("Content-Type = %q, want application/pdf", ct)
	}
	if !bytes.HasPrefix(dlRec.Body.Bytes(), []byte("%PDF-")) {
		t.Fatal("downloaded body is not a PDF")
	}
	sum := sha256.Sum256(dlRec.Body.Bytes())
	actualHash := hex.EncodeToString(sum[:])
	if actualHash != docV2.SHA256Hash || dlRec.Header().Get("X-Document-SHA256") != docV2.SHA256Hash {
		t.Fatalf("sha256 mismatch: actual=%s header=%s doc=%s", actualHash, dlRec.Header().Get("X-Document-SHA256"), docV2.SHA256Hash)
	}

	// 4. Verify endpoint confirms integrity.
	verReq := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+okonkwoCaseID+"/documents/"+docV2.ID+"/verify", nil)
	verReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	verRec := httptest.NewRecorder()
	r.ServeHTTP(verRec, verReq)
	if verRec.Code != http.StatusOK {
		t.Fatalf("verify = %d %s", verRec.Code, verRec.Body.String())
	}
	var verResp struct {
		Verified bool `json:"verified"`
	}
	_ = json.Unmarshal(verRec.Body.Bytes(), &verResp)
	if !verResp.Verified {
		t.Fatal("expected verified=true")
	}

	// 5. Cross-tenant download & verify MUST return 404.
	xReq := httptest.NewRequest(http.MethodGet, "/api/v1/trust-cases/"+okonkwoCaseID+"/documents/"+docV2.ID+"/download", nil)
	xReq.Header.Set("X-Sandbox-Firm", "harbor-trust-fiduciary")
	xRec := httptest.NewRecorder()
	r.ServeHTTP(xRec, xReq)
	if xRec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant download = %d, want 404", xRec.Code)
	}

	// 6. Archive Vance and confirm document generation fails closed with 422 case_locked.
	aReq := httptest.NewRequest(http.MethodPatch, "/api/v1/trust-cases/"+vanceCaseID+"/status", bytes.NewBufferString(`{"status":"archived"}`))
	aReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	aRec := httptest.NewRecorder()
	r.ServeHTTP(aRec, aReq)
	if aRec.Code != http.StatusOK {
		t.Fatalf("archive vance = %d", aRec.Code)
	}
	lockReq := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases/"+vanceCaseID+"/documents/generate", bytes.NewBufferString(`{"doc_type":"sovereign_recovery_kit"}`))
	lockReq.Header.Set("X-Sandbox-Firm", "apex-estate-counsel")
	lockRec := httptest.NewRecorder()
	r.ServeHTTP(lockRec, lockReq)
	if lockRec.Code != http.StatusUnprocessableEntity || !strings.Contains(lockRec.Body.String(), "case_locked") {
		t.Fatalf("archived generate = %d %s, want 422 case_locked", lockRec.Code, lockRec.Body.String())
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

func TestPhase5CheckInsSweepAuditExportBilling(t *testing.T) {
	r := newTestRouter()
	okonkwoID := "cccc1111-1111-4111-8111-000000000002"
	vanceID := "cccc1111-1111-4111-8111-000000000001"
	harborMercerID := "cccc2222-2222-4222-8222-000000000001"

	doReq := func(method, path, body, firm, role string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		if firm != "" {
			req.Header.Set("X-Sandbox-Firm", firm)
		}
		if role != "" {
			req.Header.Set("X-Sandbox-Role", role)
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. Create a fresh case on Apex, verify 3 real EIP-191 signers, deploy Safe.
	key1, _ := crypto.GenerateKey()
	key2, _ := crypto.GenerateKey()
	key3, _ := crypto.GenerateKey()
	wrongKey, _ := crypto.GenerateKey()
	addr1 := crypto.PubkeyToAddress(key1.PublicKey).Hex()
	addr2 := crypto.PubkeyToAddress(key2.PublicKey).Hex()
	addr3 := crypto.PubkeyToAddress(key3.PublicKey).Hex()

	cRec := doReq(http.MethodPost, "/api/v1/trust-cases", `{"trust_name":"Phase 5 CheckIn Trust","governing_state":"WY"}`, "apex-estate-counsel", "attorney")
	if cRec.Code != http.StatusCreated {
		t.Fatalf("create case = %d %s", cRec.Code, cRec.Body.String())
	}
	var created struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(cRec.Body.Bytes(), &created)

	signerIDs := make([]string, 3)
	roles := []string{"grantor_primary", "grantor_backup", "successor_trustee"}
	addrs := []string{addr1, addr2, addr3}

	for i := 0; i < 3; i++ {
		chRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+created.ID+"/signers/challenge",
			`{"signer_role":"`+roles[i]+`","signer_type":"hardware_wallet","wallet_address":"`+addrs[i]+`","chain_id":84532}`,
			"apex-estate-counsel", "attorney")
		if chRec.Code != http.StatusCreated {
			t.Fatalf("challenge %d = %d %s", i, chRec.Code, chRec.Body.String())
		}
		var ch struct {
			Signer struct {
				ID string `json:"id"`
			} `json:"signer"`
			ChallengeMessage string `json:"challenge_message"`
		}
		_ = json.Unmarshal(chRec.Body.Bytes(), &ch)
		signerIDs[i] = ch.Signer.ID
		k := key1
		if i == 1 {
			k = key2
		} else if i == 2 {
			k = key3
		}
		sigBytes, err := crypto.Sign(accounts.TextHash([]byte(ch.ChallengeMessage)), k)
		if err != nil {
			t.Fatalf("sign: %v", err)
		}
		sigBytes[64] += 27
		vRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+created.ID+"/signers/"+ch.Signer.ID+"/verify",
			`{"signature":"0x`+hex.EncodeToString(sigBytes)+`"}`, "apex-estate-counsel", "attorney")
		if vRec.Code != http.StatusOK {
			t.Fatalf("verify signer %d = %d %s", i, vRec.Code, vRec.Body.String())
		}
	}

	// Scheduling check-in BEFORE vault deployment fails closed (422 vault_not_verified).
	preRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+okonkwoID+"/check-ins",
		`{"vault_signer_id":"eeee2222-2222-4222-8222-000000000001"}`, "apex-estate-counsel", "attorney")
	if preRec.Code != http.StatusUnprocessableEntity || !strings.Contains(preRec.Body.String(), "vault_not_verified") {
		t.Fatalf("unverified vault check-in = %d %s, want 422 vault_not_verified", preRec.Code, preRec.Body.String())
	}

	// Deploy vault on the fresh case.
	depRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+created.ID+"/vaults/deploy",
		`{"chain_id":84532,"vault_address":"0x9999999999999999999999999999999999999999","safe_version":"1.4.1","deployment_tx_hash":"0x2222222222222222222222222222222222222222222222222222222222222222","threshold":2}`,
		"apex-estate-counsel", "attorney")
	if depRec.Code != http.StatusOK {
		t.Fatalf("deploy = %d %s", depRec.Code, depRec.Body.String())
	}

	// 2. Schedule a past-due check-in and run sweep -> overdue + case check_in_due.
	pastDue := time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339)
	ciRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+created.ID+"/check-ins",
		`{"vault_signer_id":"`+signerIDs[0]+`","due_at":"`+pastDue+`"}`, "apex-estate-counsel", "attorney")
	if ciRec.Code != http.StatusCreated {
		t.Fatalf("schedule check-in = %d %s", ciRec.Code, ciRec.Body.String())
	}
	var ci struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(ciRec.Body.Bytes(), &ci)

	// Sweep scoped to Harbor MUST NOT touch Apex's check-in.
	swHarbor := doReq(http.MethodPost, "/api/v1/check-ins/sweep", "", "harbor-trust-fiduciary", "attorney")
	if swHarbor.Code != http.StatusOK || !strings.Contains(swHarbor.Body.String(), `"marked_overdue":0`) {
		t.Fatalf("harbor sweep leaked = %d %s", swHarbor.Code, swHarbor.Body.String())
	}
	// Sweep scoped to Apex marks it overdue and flags case check_in_due.
	swApex := doReq(http.MethodPost, "/api/v1/check-ins/sweep", "", "apex-estate-counsel", "attorney")
	if swApex.Code != http.StatusOK || !strings.Contains(swApex.Body.String(), `"marked_overdue":1`) || !strings.Contains(swApex.Body.String(), `"cases_flagged_due":1`) {
		t.Fatalf("apex sweep = %d %s", swApex.Code, swApex.Body.String())
	}

	// 3. Challenge check-in -> wrong key rejected (422) -> real key completes & restores active.
	chRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+created.ID+"/check-ins/"+ci.ID+"/challenge", "", "apex-estate-counsel", "client")
	if chRec.Code != http.StatusOK {
		t.Fatalf("checkin challenge = %d %s", chRec.Code, chRec.Body.String())
	}
	var ciCh struct {
		ChallengeMessage string `json:"challenge_message"`
	}
	_ = json.Unmarshal(chRec.Body.Bytes(), &ciCh)

	badSig, _ := crypto.Sign(accounts.TextHash([]byte(ciCh.ChallengeMessage)), wrongKey)
	badSig[64] += 27
	badRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+created.ID+"/check-ins/"+ci.ID+"/verify",
		`{"signature":"0x`+hex.EncodeToString(badSig)+`"}`, "apex-estate-counsel", "client")
	if badRec.Code != http.StatusUnprocessableEntity || !strings.Contains(badRec.Body.String(), "signature_mismatch") {
		t.Fatalf("wrong key verify = %d %s, want 422 signature_mismatch", badRec.Code, badRec.Body.String())
	}

	goodSig, _ := crypto.Sign(accounts.TextHash([]byte(ciCh.ChallengeMessage)), key1)
	goodSig[64] += 27
	okRec := doReq(http.MethodPost, "/api/v1/trust-cases/"+created.ID+"/check-ins/"+ci.ID+"/verify",
		`{"signature":"0x`+hex.EncodeToString(goodSig)+`"}`, "apex-estate-counsel", "client")
	if okRec.Code != http.StatusOK {
		t.Fatalf("valid checkin verify = %d %s", okRec.Code, okRec.Body.String())
	}
	var verCI struct {
		CaseStatus  string `json:"case_status"`
		NextCheckIn *struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"next_check_in"`
	}
	_ = json.Unmarshal(okRec.Body.Bytes(), &verCI)
	if verCI.CaseStatus != "active" || verCI.NextCheckIn == nil || verCI.NextCheckIn.Status != "pending" {
		t.Fatalf("unexpected verify response: %s", okRec.Body.String())
	}

	// 4. Audit CSV & JSON export + RBAC + cross-tenant 404 + formula neutralization.
	if got := sanitizeCSVCell("=SUM(A1:A2)"); got != "'=SUM(A1:A2)" {
		t.Fatalf("formula sanitization failed: %q", got)
	}
	if rec := doReq(http.MethodGet, "/api/v1/audit-logs/export?format=csv", "", "apex-estate-counsel", "client"); rec.Code != http.StatusForbidden {
		t.Fatalf("client audit export = %d, want 403", rec.Code)
	}
	if rec := doReq(http.MethodGet, "/api/v1/audit-logs/export?format=csv&case_id="+harborMercerID, "", "apex-estate-counsel", "attorney"); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant audit export = %d, want 404", rec.Code)
	}

	for _, fmtName := range []string{"csv", "json"} {
		exRec := doReq(http.MethodGet, "/api/v1/audit-logs/export?format="+fmtName+"&case_id="+vanceID, "", "apex-estate-counsel", "attorney")
		if exRec.Code != http.StatusOK {
			t.Fatalf("export %s = %d %s", fmtName, exRec.Code, exRec.Body.String())
		}
		sum := sha256.Sum256(exRec.Body.Bytes())
		if got := exRec.Header().Get("X-Export-SHA256"); got != hex.EncodeToString(sum[:]) {
			t.Fatalf("export %s sha256 mismatch: header=%s body=%s", fmtName, got, hex.EncodeToString(sum[:]))
		}
	}

	// 5. Stripe billing summary, role guard, beta feature-flag 409, webhook 503.
	bSum := doReq(http.MethodGet, "/api/v1/billing/summary", "", "apex-estate-counsel", "attorney")
	if bSum.Code != http.StatusOK || !strings.Contains(bSum.Body.String(), `"billing_enabled":false`) {
		t.Fatalf("billing summary = %d %s", bSum.Code, bSum.Body.String())
	}
	if rec := doReq(http.MethodPost, "/api/v1/billing/checkout-session", `{"plan":"firm_pro"}`, "apex-estate-counsel", "attorney"); rec.Code != http.StatusForbidden {
		t.Fatalf("attorney checkout = %d, want 403", rec.Code)
	}
	if rec := doReq(http.MethodPost, "/api/v1/billing/checkout-session", `{"plan":"firm_pro"}`, "apex-estate-counsel", "firm_admin"); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "billing_disabled") {
		t.Fatalf("admin checkout beta = %d %s, want 409 billing_disabled", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPost, "/api/v1/billing/webhook", `{}`, "", ""); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unconfigured webhook = %d, want 503", rec.Code)
	}

	// With webhook secret enabled, forged signature fails with 400.
	rHook := NewRouter(Config{
		Store:       store.NewMemorySandboxStore(),
		Billing:     billing.NewService(billing.Config{Enabled: true, WebhookSecret: "whsec_test"}),
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		SandboxMode: true,
	})
	whReq := httptest.NewRequest(http.MethodPost, "/api/v1/billing/webhook", bytes.NewBufferString(`{"id":"evt_1","type":"checkout.session.completed"}`))
	whReq.Header.Set("Stripe-Signature", "t=123,v1=bad")
	whRec := httptest.NewRecorder()
	rHook.ServeHTTP(whRec, whReq)
	if whRec.Code != http.StatusBadRequest {
		t.Fatalf("forged webhook = %d, want 400", whRec.Code)
	}
}

func TestSPACacheControlHeaders(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "assets"), 0o755)
	_ = os.WriteFile(filepath.Join(dir, "index.html"), []byte("<!doctype html><html><body>ok</body></html>"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "assets", "app-abc123.js"), []byte("console.log('ok')"), 0o644)

	r := NewRouter(Config{
		Store:       store.NewMemorySandboxStore(),
		StaticDir:   dir,
		Logger:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		SandboxMode: true,
	})

	for _, path := range []string{"/", "/invite/some-token"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s status = %d, want 200", path, rec.Code)
		}
		if cc := rec.Header().Get("Cache-Control"); cc != "no-cache, no-store, must-revalidate" {
			t.Fatalf("%s Cache-Control = %q", path, cc)
		}
	}

	assetReq := httptest.NewRequest(http.MethodGet, "/assets/app-abc123.js", nil)
	assetRec := httptest.NewRecorder()
	r.ServeHTTP(assetRec, assetReq)
	if assetRec.Code != http.StatusOK {
		t.Fatalf("asset status = %d, want 200", assetRec.Code)
	}
	if cc := assetRec.Header().Get("Cache-Control"); cc != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q", cc)
	}
}
