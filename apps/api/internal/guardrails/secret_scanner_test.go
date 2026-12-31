package guardrails

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestScanPayload(t *testing.T) {
	tests := []struct {
		name       string
		payload    string
		wantOK     bool
		wantSubstr string
	}{
		{
			name:       "rejects 12-word BIP-39 mnemonic",
			payload:    `{"trust_name":"abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"}`,
			wantOK:     false,
			wantSubstr: "BIP-39",
		},
		{
			name:       "rejects 24-word BIP-39 mnemonic",
			payload:    `{"note":"legal winner thank year wave sausage worth useful legal winner thank year wave sausage worth useful legal winner thank year wave sausage worth title"}`,
			wantOK:     false,
			wantSubstr: "BIP-39",
		},
		{
			name:       "rejects 0x-prefixed 64-hex private key",
			payload:    `{"wallet_address":"0x4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318"}`,
			wantOK:     false,
			wantSubstr: "64-character hex",
		},
		{
			name:       "rejects raw 64-hex private key",
			payload:    `{"trust_name":"4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318"}`,
			wantOK:     false,
			wantSubstr: "64-character hex",
		},
		{
			name:       "rejects xprv extended private key",
			payload:    `{"key":"xprv9s21ZrQH143K3QTDL4LXw2F7HEK3wJUD2nW2nRk4stbPy6cq3jPPqjiChkVvvNKmPGJxWUtg6LnF5kejMRNNU3TGtRBeJgk33yuGBxrMPHi"}`,
			wantOK:     false,
			wantSubstr: "xprv",
		},
		{
			name:       "rejects tprv extended private key",
			payload:    `{"key":"tprv8ZgxMBicQKsPd7Uf69XL1XwhmjHopUGep8GuEiJDZmbQz6o58LninorQAfcKYQbtRnAh3SdQ31247YJv1y16iB3dQ12345"}`,
			wantOK:     false,
			wantSubstr: "xprv",
		},
		{
			name:       "rejects PEM private key",
			payload:    `{"note":"-----BEGIN EC PRIVATE KEY-----\nMHcCAQEE\n-----END EC PRIVATE KEY-----"}`,
			wantOK:     false,
			wantSubstr: "PEM",
		},
		{
			name:       "rejects forbidden key seedPhrase",
			payload:    `{"seedPhrase":"anything here"}`,
			wantOK:     false,
			wantSubstr: "seed_phrase",
		},
		{
			name:       "rejects forbidden key location_hint",
			payload:    `{"location_hint":"Chase Safe Deposit Box #12"}`,
			wantOK:     false,
			wantSubstr: "location_hint",
		},
		{
			name:    "allows allowlisted deployment_tx_hash",
			payload: `{"deployment_tx_hash":"0x4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318"}`,
			wantOK:  true,
		},
		{
			name:    "allows allowlisted sha256_hash",
			payload: `{"sha256_hash":"9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"}`,
			wantOK:  true,
		},
		{
			name:    "allows valid 40-hex Ethereum Safe address",
			payload: `{"vault_address":"0x71C7656EC7ab88b098defB751B7401B5f6d8976F"}`,
			wantOK:  true,
		},
		{
			name:    "allows server-blind EncryptedEnvelope JSON",
			payload: `{"encrypted_location_hint":{"v":1,"alg":"AES-256-GCM","kdf":"PBKDF2-SHA256","iterations":600000,"salt":"c2FsdDEyMzQ1Njc4","iv":"aXYxMjM0NTY3ODkw","ciphertext":"QUJDREVGR0hJSktMTU5PUA=="}}`,
			wantOK:  true,
		},
		{
			name:    "allows normal legal trust title without false positives",
			payload: `{"trust_name":"The Evelyn and Marcus Vance Irrevocable Digital Asset Family Trust of 2026","governing_state":"TX"}`,
			wantOK:  true,
		},
		{
			name:    "allows empty body",
			payload: ``,
			wantOK:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reason, ok := ScanPayload([]byte(tc.payload))
			if ok != tc.wantOK {
				t.Fatalf("ScanPayload() ok = %v, want %v (reason=%q)", ok, tc.wantOK, reason)
			}
			if !tc.wantOK && !strings.Contains(reason, tc.wantSubstr) {
				t.Fatalf("ScanPayload() reason = %q, want substring %q", reason, tc.wantSubstr)
			}
		})
	}
}

func TestSecretScannerMiddlewareNeverEchoesSecret(t *testing.T) {
	secret := "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	body := `{"trust_name":"` + secret + `"}`

	handlerCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	SecretScannerMiddleware(next).ServeHTTP(rec, req)

	if handlerCalled {
		t.Fatal("expected middleware to block request before handler")
	}
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422", rec.Code)
	}
	respBody := rec.Body.String()
	if strings.Contains(respBody, "abandon") {
		t.Fatalf("response echoed secret phrase: %s", respBody)
	}

	var parsed map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if parsed["code"] != "ZERO_CUSTODY_VIOLATION" {
		t.Fatalf("code = %q, want ZERO_CUSTODY_VIOLATION", parsed["code"])
	}
}

func TestSecretScannerMiddlewareAllowsCleanPayload(t *testing.T) {
	body := `{"trust_name":"The Doe Family Revocable Trust","governing_state":"WY"}`
	var received string
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := new(bytes.Buffer)
		_, _ = buf.ReadFrom(r.Body)
		received = buf.String()
		w.WriteHeader(http.StatusCreated)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/trust-cases", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	SecretScannerMiddleware(next).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", rec.Code)
	}
	if received != body {
		t.Fatalf("restored body mismatch: got %q, want %q", received, body)
	}
}
