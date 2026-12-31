package ethverify

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	ErrInvalidAddress    = errors.New("invalid Ethereum address")
	ErrInvalidSignature  = errors.New("invalid EIP-191 signature format")
	ErrSignatureMismatch = errors.New("recovered signer does not match expected wallet address")
)

// NormalizeAddress validates an Ethereum hex address and returns its EIP-55 checksummed form.
func NormalizeAddress(addr string) (string, error) {
	trimmed := strings.TrimSpace(addr)
	if !common.IsHexAddress(trimmed) {
		return "", ErrInvalidAddress
	}
	return common.HexToAddress(trimmed).Hex(), nil
}

// BuildSignerChallengeMessage builds the exact deterministic EIP-191 message
// signed by the grantor or successor wallet to prove public-key control.
func BuildSignerChallengeMessage(caseID, signerRole, walletAddress, nonce string, expiresAt time.Time) string {
	return fmt.Sprintf(
		"Crypto Trust — Signer Key Ownership Proof\n\nTrust Case ID: %s\nSigner Role: %s\nWallet Address: %s\nNonce: %s\nExpires At: %s\n\nNotice: Signing proves public-key control only. Zero funds are moved.",
		caseID,
		signerRole,
		walletAddress,
		nonce,
		expiresAt.UTC().Format(time.RFC3339),
	)
}

// BuildCheckInChallengeMessage builds the exact deterministic EIP-191 message
// signed during an annual hardware-wallet check-in proof-of-life event.
func BuildCheckInChallengeMessage(caseID, checkInID, signerRole, walletAddress, nonce string, expiresAt time.Time) string {
	return fmt.Sprintf(
		"Crypto Trust — Annual Hardware Wallet Check-In Proof\n\nTrust Case ID: %s\nCheck-In ID: %s\nSigner Role: %s\nWallet Address: %s\nNonce: %s\nExpires At: %s\n\nNotice: Signing confirms continued wallet access only. Zero funds are moved.",
		caseID,
		checkInID,
		signerRole,
		walletAddress,
		nonce,
		expiresAt.UTC().Format(time.RFC3339),
	)
}

// VerifyEIP191 recovers the secp256k1 signer of an EIP-191 personal_sign message
// and asserts that it matches expectedAddress (case-insensitive).
func VerifyEIP191(message, sigHex, expectedAddress string) (string, error) {
	checksumExpected, err := NormalizeAddress(expectedAddress)
	if err != nil {
		return "", err
	}

	cleaned := strings.TrimPrefix(strings.TrimSpace(sigHex), "0x")
	cleaned = strings.TrimPrefix(cleaned, "0X")
	sigBytes, err := hex.DecodeString(cleaned)
	if err != nil || len(sigBytes) != 65 {
		return "", ErrInvalidSignature
	}

	// Copy to avoid mutating caller slice; normalize MetaMask-style v (27/28 -> 0/1).
	sig := make([]byte, 65)
	copy(sig, sigBytes)
	switch sig[64] {
	case 0, 1:
	case 27, 28:
		sig[64] -= 27
	default:
		return "", ErrInvalidSignature
	}

	digest := accounts.TextHash([]byte(message))
	pubKey, err := crypto.SigToPub(digest, sig)
	if err != nil {
		return "", ErrInvalidSignature
	}

	recovered := crypto.PubkeyToAddress(*pubKey).Hex()
	if !strings.EqualFold(recovered, checksumExpected) {
		return recovered, ErrSignatureMismatch
	}
	return recovered, nil
}
