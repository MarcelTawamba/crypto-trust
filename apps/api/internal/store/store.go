package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrInvalidTransition = errors.New("invalid trust case status transition")
	ErrInvitationExpired = errors.New("invitation has expired")
	ErrInvitationUsed    = errors.New("invitation has already been accepted")
)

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
	ListAuditLogs(ctx context.Context, firmID uuid.UUID, limit int) ([]domain.AuditLog, error)
	AppendAuditLog(ctx context.Context, entry domain.AuditLog) (domain.AuditLog, error)
}
