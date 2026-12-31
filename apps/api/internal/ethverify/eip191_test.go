package ethverify

import (
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/crypto"
)

func signEIP191(t *testing.T, key *ecdsa.PrivateKey, msg string, legacyV bool) string {
	t.Helper()
	hash := accounts.TextHash([]byte(msg))
	sig, err := crypto.Sign(hash, key)
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	if legacyV {
		sig[64] += 27
	}
	return "0x" + hex.EncodeToString(sig)
}

func TestVerifyEIP191(t *testing.T) {
	keyA, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate keyA: %v", err)
	}
	addrA := crypto.PubkeyToAddress(keyA.PublicKey).Hex()

	keyB, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate keyB: %v", err)
	}
	addrB := crypto.PubkeyToAddress(keyB.PublicKey).Hex()

	expires := time.Now().UTC().Add(15 * time.Minute).Truncate(time.Second)
	msg := BuildSignerChallengeMessage("case-123", "grantor_primary", addrA, "abcdef123456", expires)

	t.Run("accepts valid signature with v in {0,1}", func(t *testing.T) {
		sig := signEIP191(t, keyA, msg, false)
		rec, err := VerifyEIP191(msg, sig, addrA)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rec != addrA {
			t.Fatalf("recovered = %s, want %s", rec, addrA)
		}
	})

	t.Run("accepts valid MetaMask-style signature with v in {27,28}", func(t *testing.T) {
		sig := signEIP191(t, keyA, msg, true)
		rec, err := VerifyEIP191(msg, sig, addrA)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if rec != addrA {
			t.Fatalf("recovered = %s, want %s", rec, addrA)
		}
	})

	t.Run("rejects signature from wrong signer", func(t *testing.T) {
		sig := signEIP191(t, keyB, msg, true)
		_, err := VerifyEIP191(msg, sig, addrA)
		if !errors.Is(err, ErrSignatureMismatch) {
			t.Fatalf("err = %v, want ErrSignatureMismatch (addrB=%s)", err, addrB)
		}
	})

	t.Run("rejects mutated message", func(t *testing.T) {
		sig := signEIP191(t, keyA, msg, true)
		mutated := BuildSignerChallengeMessage("case-123", "successor_trustee", addrA, "abcdef123456", expires)
		_, err := VerifyEIP191(mutated, sig, addrA)
		if !errors.Is(err, ErrSignatureMismatch) {
			t.Fatalf("err = %v, want ErrSignatureMismatch", err)
		}
	})

	t.Run("rejects malformed signature hex", func(t *testing.T) {
		if _, err := VerifyEIP191(msg, "0xdeadbeef", addrA); !errors.Is(err, ErrInvalidSignature) {
			t.Fatalf("err = %v, want ErrInvalidSignature", err)
		}
	})
}

func TestNormalizeAddress(t *testing.T) {
	got, err := NormalizeAddress("0x71c7656ec7ab88b098defb751b7401b5f6d8976f")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "0x71C7656EC7ab88b098defB751B7401B5f6d8976F"
	if got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
	if _, err := NormalizeAddress("not-an-address"); !errors.Is(err, ErrInvalidAddress) {
		t.Fatalf("expected ErrInvalidAddress, got %v", err)
	}
}

func TestVerifyCheckInChallengeMessage(t *testing.T) {
	keyA, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate keyA: %v", err)
	}
	addrA := crypto.PubkeyToAddress(keyA.PublicKey).Hex()

	keyB, err := crypto.GenerateKey()
	if err != nil {
		t.Fatalf("generate keyB: %v", err)
	}

	expires := time.Now().UTC().Add(15 * time.Minute).Truncate(time.Second)
	msg := BuildCheckInChallengeMessage("case-1", "checkin-1", "grantor_primary", addrA, "deadbeef01020304", expires)

	sigA := signEIP191(t, keyA, msg, true)
	rec, err := VerifyEIP191(msg, sigA, addrA)
	if err != nil {
		t.Fatalf("expected valid check-in signature, got %v", err)
	}
	if rec != addrA {
		t.Fatalf("recovered = %s, want %s", rec, addrA)
	}

	sigB := signEIP191(t, keyB, msg, true)
	if _, err := VerifyEIP191(msg, sigB, addrA); !errors.Is(err, ErrSignatureMismatch) {
		t.Fatalf("expected ErrSignatureMismatch for wrong signer, got %v", err)
	}
}
