package domain

import (
	"time"

	"github.com/google/uuid"
)

// Zero-Custody Invariant:
// None of the domain structs in this package may ever model private keys,
// BIP-39 mnemonic seed phrases, extended private keys (xprv), or plaintext
// physical wallet storage locations.

const (
	RoleFirmAdmin = "firm_admin"
	RoleAttorney  = "attorney"
	RoleClient    = "client"
	RoleSuccessor = "successor"
	RoleAdvisor   = "advisor"
)

const (
	TopologyGrantorMajority      = "grantor_majority_2_of_3"
	TopologyCollaborativeAdvisor = "collaborative_advisor_2_of_3"
	TopologyTimelockedRecovery   = "timelocked_recovery"
)

const (
	CaseStatusDraft        = "draft"
	CaseStatusOnboarding   = "onboarding"
	CaseStatusVaultPending = "vault_pending"
	CaseStatusActive       = "active"
	CaseStatusCheckInDue   = "check_in_due"
	CaseStatusTriggered    = "triggered"
	CaseStatusArchived     = "archived"
)

// EncryptedEnvelope represents a server-blind client-side Web Crypto blob.
type EncryptedEnvelope struct {
	Version    int    `json:"v"`
	Alg        string `json:"alg"`
	KDF        string `json:"kdf"`
	Iterations int    `json:"iterations"`
	Salt       string `json:"salt"`
	IV         string `json:"iv"`
	Ciphertext string `json:"ciphertext"`
}

type Firm struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	Slug               string    `json:"slug"`
	BrandPrimaryColor  string    `json:"brand_primary_color"`
	LogoURL            *string   `json:"logo_url"`
	JurisdictionState  *string   `json:"jurisdiction_state"`
	SubscriptionStatus string    `json:"subscription_status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type User struct {
	ID             uuid.UUID `json:"id"`
	ExternalAuthID string    `json:"external_auth_id"`
	Email          string    `json:"email"`
	FullName       string    `json:"full_name"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type FirmMembership struct {
	ID        uuid.UUID `json:"id"`
	FirmID    uuid.UUID `json:"firm_id"`
	UserID    uuid.UUID `json:"user_id"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type TrustCase struct {
	ID              uuid.UUID  `json:"id"`
	FirmID          uuid.UUID  `json:"firm_id"`
	ClientID        *uuid.UUID `json:"client_id"`
	AttorneyID      *uuid.UUID `json:"attorney_id"`
	TrustName       string     `json:"trust_name"`
	GoverningState  string     `json:"governing_state"`
	KeyTopology     string     `json:"key_topology"`
	Status          string     `json:"status"`
	SignerCount     int        `json:"signer_count"`
	VerifiedSigners int        `json:"verified_signers"`
	VaultAddress    *string    `json:"vault_address,omitempty"`
	ChainID         *int       `json:"chain_id,omitempty"`
	ClientEmail     *string    `json:"client_email,omitempty"`
	NextCheckInAt   *time.Time `json:"next_check_in_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type AssetInventoryItem struct {
	ID                 uuid.UUID          `json:"id"`
	FirmID             uuid.UUID          `json:"firm_id"`
	TrustCaseID        uuid.UUID          `json:"trust_case_id"`
	AssetCategory      string             `json:"asset_category"`
	InstitutionOrLabel string             `json:"institution_or_label"`
	PublicIdentifier   *string            `json:"public_identifier"`
	NetworkHint        *string            `json:"network_hint"`
	EncryptedNotes     *EncryptedEnvelope `json:"encrypted_notes"`
	CreatedAt          time.Time          `json:"created_at"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

type Vault struct {
	ID               uuid.UUID `json:"id"`
	FirmID           uuid.UUID `json:"firm_id"`
	TrustCaseID      uuid.UUID `json:"trust_case_id"`
	ChainFamily      string    `json:"chain_family"`
	ChainID          *int      `json:"chain_id"`
	VaultAddress     string    `json:"vault_address"`
	Descriptor       *string   `json:"descriptor"`
	SafeVersion      *string   `json:"safe_version"`
	DeploymentTxHash *string   `json:"deployment_tx_hash"`
	Threshold        int       `json:"threshold"`
	SignerCount      int       `json:"signer_count"`
	IsVerified       bool      `json:"is_verified"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type VaultSigner struct {
	ID                    uuid.UUID          `json:"id"`
	FirmID                uuid.UUID          `json:"firm_id"`
	VaultID               uuid.UUID          `json:"vault_id"`
	UserID                *uuid.UUID         `json:"user_id"`
	SignerRole            string             `json:"signer_role"`
	SignerType            string             `json:"signer_type"`
	WalletAddress         string             `json:"wallet_address"`
	HardwareLabel         *string            `json:"hardware_label"`
	EncryptedLocationHint *EncryptedEnvelope `json:"encrypted_location_hint"`
	VerificationSignature *string            `json:"verification_signature,omitempty"`
	VerifiedAt            *time.Time         `json:"verified_at"`
	CreatedAt             time.Time          `json:"created_at"`
}

type Document struct {
	ID                uuid.UUID  `json:"id"`
	FirmID            uuid.UUID  `json:"firm_id"`
	TrustCaseID       uuid.UUID  `json:"trust_case_id"`
	DocType           string     `json:"doc_type"`
	StoragePath       string     `json:"storage_path"`
	SHA256Hash        string     `json:"sha256_hash"`
	Version           int        `json:"version"`
	GeneratedByUserID *uuid.UUID `json:"generated_by_user_id"`
	GeneratedAt       time.Time  `json:"generated_at"`
}

type CheckIn struct {
	ID                    uuid.UUID  `json:"id"`
	FirmID                uuid.UUID  `json:"firm_id"`
	TrustCaseID           uuid.UUID  `json:"trust_case_id"`
	VaultSignerID         uuid.UUID  `json:"vault_signer_id"`
	DueAt                 time.Time  `json:"due_at"`
	CompletedAt           *time.Time `json:"completed_at"`
	VerificationSignature *string    `json:"verification_signature,omitempty"`
	Status                string     `json:"status"`
	CreatedAt             time.Time  `json:"created_at"`
}

type AuditLog struct {
	ID          uuid.UUID      `json:"id"`
	FirmID      uuid.UUID      `json:"firm_id"`
	TrustCaseID *uuid.UUID     `json:"trust_case_id"`
	ActorUserID *uuid.UUID     `json:"actor_user_id"`
	Action      string         `json:"action"`
	IPHash      *string        `json:"ip_hash,omitempty"`
	Metadata    map[string]any `json:"metadata"`
	CreatedAt   time.Time      `json:"created_at"`
}

type TrustCaseDetail struct {
	TrustCase      TrustCase            `json:"trust_case"`
	Vaults         []Vault              `json:"vaults"`
	Signers        []VaultSigner        `json:"signers"`
	AssetInventory []AssetInventoryItem `json:"asset_inventory"`
	Documents      []Document           `json:"documents"`
	CheckIns       []CheckIn            `json:"check_ins"`
	AuditLogs      []AuditLog           `json:"audit_logs"`
}

type CreateTrustCaseInput struct {
	TrustName      string `json:"trust_name"`
	GoverningState string `json:"governing_state"`
	KeyTopology    string `json:"key_topology"`
	ClientEmail    string `json:"client_email"`
	SuccessorEmail string `json:"successor_email"`
}
