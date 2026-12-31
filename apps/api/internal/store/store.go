package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrInvalidTransition = errors.New("invalid trust case status transition")
	ErrInvitationExpired = errors.New("invitation has expired")
	ErrInvitationUsed    = errors.New("invitation has already been accepted")
	ErrChallengeMissing  = errors.New("no active verification challenge for signer")
	ErrChallengeExpired  = errors.New("verification challenge has expired")
	ErrSignatureMismatch = errors.New("signature verification failed for wallet address")
	ErrUnverifiedSigners      = errors.New("all required signers must be EIP-191 verified before vault deployment")
	ErrVaultNotVerified       = errors.New("cannot activate trust case before a verified multi-sig vault is deployed")
	ErrCaseLocked             = errors.New("trust case is archived or triggered and cannot be modified")
	ErrVaultAlreadyDeployed   = errors.New("vault is already deployed and verified; signers cannot be modified")
	ErrSignersRequired        = errors.New("at least one signer must be registered before moving to vault_pending")
	ErrDuplicateSignerAddress = errors.New("wallet address is already assigned to another signer role in this vault")
	ErrInvalidAddress         = errors.New("invalid Ethereum address")
	ErrCheckInClosed          = errors.New("check-in is already completed or skipped")
)

// EncodeCheckInNonce packs a 128-bit nonce and RFC3339 expiry into the existing
// check_ins.verification_nonce column so TTL works identically without a migration.
func EncodeCheckInNonce(nonce string, expiresAt time.Time) string {
	return fmt.Sprintf("%s|%s", nonce, expiresAt.UTC().Format(time.RFC3339))
}

// DecodeCheckInNonce unpacks a nonce and expiry encoded by EncodeCheckInNonce.
func DecodeCheckInNonce(raw string) (string, time.Time, error) {
	parts := strings.SplitN(strings.TrimSpace(raw), "|", 2)
	if len(parts) != 2 || parts[0] == "" {
		return "", time.Time{}, ErrChallengeMissing
	}
	exp, err := time.Parse(time.RFC3339, parts[1])
	if err != nil {
		return "", time.Time{}, ErrChallengeMissing
	}
	return parts[0], exp.UTC(), nil
}

// GenerateInviteToken creates a 256-bit cryptographically random URL-safe token
// alongside its SHA-256 hex digest (only the hash is persisted).
func GenerateInviteToken() (rawToken string, tokenHash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	rawToken = base64.RawURLEncoding.EncodeToString(b)
	return rawToken, HashInviteToken(rawToken), nil
}

// GenerateChallengeNonce creates a 128-bit single-use random hex nonce.
func GenerateChallengeNonce() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashInviteToken returns the lowercase SHA-256 hex digest of a raw invite token.
func HashInviteToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

// Store enforces explicit firm_id tenant scoping on every firm-owned query.
type Store interface {
	Mode() string
	ListFirms(ctx context.Context) ([]domain.Firm, error)
	GetFirmByID(ctx context.Context, firmID uuid.UUID) (domain.Firm, error)
	GetFirmBySlug(ctx context.Context, slug string) (domain.Firm, error)
	ListTrustCases(ctx context.Context, firmID uuid.UUID) ([]domain.TrustCase, error)
	GetTrustCaseDetail(ctx context.Context, firmID, caseID uuid.UUID) (domain.TrustCaseDetail, error)
	CreateTrustCase(ctx context.Context, firmID, actorUserID uuid.UUID, input domain.CreateTrustCaseInput) (domain.TrustCase, error)
	UpdateTrustCaseStatus(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, nextStatus string) (domain.TrustCase, error)
	CreateInvitation(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.CreateInvitationInput) (domain.CaseInvitation, string, error)
	GetInvitationPreviewByToken(ctx context.Context, rawToken string) (domain.InvitationPreview, error)
	AcceptInvitation(ctx context.Context, rawToken, fullName string) (domain.AcceptInvitationResponse, error)
	AddAssetInventory(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.CreateAssetInventoryInput) (domain.AssetInventoryItem, error)
	DeleteAssetInventory(ctx context.Context, firmID, caseID, assetID, actorUserID uuid.UUID) error
	UpdateSignerEncryptedHint(ctx context.Context, firmID, caseID, signerID, actorUserID uuid.UUID, input domain.UpdateSignerEncryptedHintInput) (domain.VaultSigner, error)
	IssueSignerChallenge(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.SignerChallengeInput) (domain.SignerChallengeResponse, error)
	VerifySignerSignature(ctx context.Context, firmID, caseID, signerID, actorUserID uuid.UUID, signature string) (domain.VaultSigner, error)
	FinalizeVaultDeployment(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.DeployVaultInput) (domain.Vault, error)
	GetVaultByID(ctx context.Context, firmID, caseID, vaultID uuid.UUID) (domain.Vault, error)
	CreateDocumentRecord(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, docType, storagePath, sha256Hash string) (domain.Document, error)
	GetDocumentByID(ctx context.Context, firmID, caseID, docID uuid.UUID) (domain.Document, error)
	UpdateDocumentHash(ctx context.Context, firmID, caseID, docID uuid.UUID, sha256Hash string) error
	ScheduleCheckIn(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.ScheduleCheckInInput) (domain.CheckIn, error)
	IssueCheckInChallenge(ctx context.Context, firmID, caseID, checkInID, actorUserID uuid.UUID) (domain.CheckInChallengeResponse, error)
	VerifyCheckInSignature(ctx context.Context, firmID, caseID, checkInID, actorUserID uuid.UUID, signature string) (domain.VerifyCheckInResponse, error)
	SkipCheckIn(ctx context.Context, firmID, caseID, checkInID, actorUserID uuid.UUID) (domain.CheckIn, error)
	SweepOverdueCheckIns(ctx context.Context, firmID *uuid.UUID, now time.Time) (domain.CheckInSweepResult, error)
	ListAuditLogs(ctx context.Context, firmID uuid.UUID, limit int) ([]domain.AuditLog, error)
	ListAuditLogsFiltered(ctx context.Context, firmID uuid.UUID, caseID *uuid.UUID, limit int) ([]domain.AuditLog, error)
	AppendAuditLog(ctx context.Context, entry domain.AuditLog) (domain.AuditLog, error)
	UpdateFirmBilling(ctx context.Context, firmID uuid.UUID, subscriptionStatus string, stripeCustomerID *string) (domain.Firm, error)
}
