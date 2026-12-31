package domain

import (
	"encoding/base64"
	"errors"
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

var allowedStatusTransitions = map[string]map[string]bool{
	CaseStatusDraft: {
		CaseStatusOnboarding: true,
		CaseStatusArchived:   true,
	},
	CaseStatusOnboarding: {
		CaseStatusVaultPending: true,
		CaseStatusArchived:     true,
	},
	CaseStatusVaultPending: {
		CaseStatusActive:     true,
		CaseStatusOnboarding: true,
		CaseStatusArchived:   true,
	},
	CaseStatusActive: {
		CaseStatusCheckInDue: true,
		CaseStatusTriggered:  true,
		CaseStatusArchived:   true,
	},
	CaseStatusCheckInDue: {
		CaseStatusActive:    true,
		CaseStatusTriggered: true,
		CaseStatusArchived:  true,
	},
	CaseStatusTriggered: {
		CaseStatusArchived: true,
	},
	CaseStatusArchived: {},
}

// ValidateStatusTransition returns true when moving a trust case from -> to
// is permitted by the lifecycle state machine.
func ValidateStatusTransition(from, to string) bool {
	next, ok := allowedStatusTransitions[from]
	if !ok {
		return false
	}
	return next[to]
}

// AllowedTransitions returns the ordered list of valid next statuses.
func AllowedTransitions(from string) []string {
	switch from {
	case CaseStatusDraft:
		return []string{CaseStatusOnboarding, CaseStatusArchived}
	case CaseStatusOnboarding:
		return []string{CaseStatusVaultPending, CaseStatusArchived}
	case CaseStatusVaultPending:
		return []string{CaseStatusActive, CaseStatusOnboarding, CaseStatusArchived}
	case CaseStatusActive:
		return []string{CaseStatusCheckInDue, CaseStatusTriggered, CaseStatusArchived}
	case CaseStatusCheckInDue:
		return []string{CaseStatusActive, CaseStatusTriggered, CaseStatusArchived}
	case CaseStatusTriggered:
		return []string{CaseStatusArchived}
	default:
		return []string{}
	}
}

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

// ValidateEncryptedEnvelope ensures the API only persists well-formed
// AES-256-GCM / PBKDF2-SHA256 client-side ciphertext envelopes.
func ValidateEncryptedEnvelope(env *EncryptedEnvelope) error {
	if env == nil {
		return errors.New("encrypted envelope is required")
	}
	if env.Version != 1 {
		return errors.New("encrypted envelope version must be 1")
	}
	if env.Alg != "AES-256-GCM" {
		return errors.New("encrypted envelope alg must be AES-256-GCM")
	}
	if env.KDF != "PBKDF2-SHA256" {
		return errors.New("encrypted envelope kdf must be PBKDF2-SHA256")
	}
	if env.Iterations < 100000 {
		return errors.New("encrypted envelope iterations must be at least 100000")
	}

	saltBytes, err := base64.StdEncoding.DecodeString(env.Salt)
	if err != nil || len(saltBytes) < 16 {
		return errors.New("encrypted envelope salt must be valid base64 with at least 16 bytes")
	}
	ivBytes, err := base64.StdEncoding.DecodeString(env.IV)
	if err != nil || len(ivBytes) != 12 {
		return errors.New("encrypted envelope iv must be valid base64 with exactly 12 bytes")
	}
	ctBytes, err := base64.StdEncoding.DecodeString(env.Ciphertext)
	if err != nil || len(ctBytes) < 16 {
		return errors.New("encrypted envelope ciphertext must be valid base64 with at least 16 bytes")
	}
	return nil
}

type Firm struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	Slug               string    `json:"slug"`
	BrandPrimaryColor  string    `json:"brand_primary_color"`
	LogoURL            *string   `json:"logo_url"`
	JurisdictionState  *string   `json:"jurisdiction_state"`
	SubscriptionStatus string    `json:"subscription_status"`
	StripeCustomerID   *string   `json:"-"`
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

type CaseInvitation struct {
	ID              uuid.UUID  `json:"id"`
	FirmID          uuid.UUID  `json:"firm_id"`
	TrustCaseID     uuid.UUID  `json:"trust_case_id"`
	InvitedByUserID *uuid.UUID `json:"invited_by_user_id"`
	Email           string     `json:"email"`
	Role            string     `json:"role"`
	TokenHash       string     `json:"-"`
	ExpiresAt       time.Time  `json:"expires_at"`
	AcceptedAt      *time.Time `json:"accepted_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type InvitationPreview struct {
	FirmName          string     `json:"firm_name"`
	FirmSlug          string     `json:"firm_slug"`
	BrandPrimaryColor string     `json:"brand_primary_color"`
	TrustName         string     `json:"trust_name"`
	GoverningState    string     `json:"governing_state"`
	Role              string     `json:"role"`
	Email             string     `json:"email"`
	ExpiresAt         time.Time  `json:"expires_at"`
	AcceptedAt        *time.Time `json:"accepted_at"`
}

type CreateInvitationInput struct {
	Email string `json:"email"`
	Role  string `json:"role"`
}

type CreateInvitationResponse struct {
	Invitation  CaseInvitation `json:"invitation"`
	InviteToken string         `json:"invite_token"`
	InviteURL   string         `json:"invite_url"`
}

type AcceptInvitationInput struct {
	FullName string `json:"full_name"`
}

type AcceptInvitationResponse struct {
	Invitation  CaseInvitation `json:"invitation"`
	TrustCaseID uuid.UUID      `json:"trust_case_id"`
	FirmSlug    string         `json:"firm_slug"`
	Role        string         `json:"role"`
}

type UpdateTrustCaseStatusInput struct {
	Status string `json:"status"`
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

type CreateAssetInventoryInput struct {
	AssetCategory      string             `json:"asset_category"`
	InstitutionOrLabel string             `json:"institution_or_label"`
	PublicIdentifier   string             `json:"public_identifier"`
	NetworkHint        string             `json:"network_hint"`
	EncryptedNotes     *EncryptedEnvelope `json:"encrypted_notes"`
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

type UpdateSignerEncryptedHintInput struct {
	EncryptedLocationHint *EncryptedEnvelope `json:"encrypted_location_hint"`
}

type SignerChallengeInput struct {
	SignerRole    string `json:"signer_role"`
	SignerType    string `json:"signer_type"`
	WalletAddress string `json:"wallet_address"`
	HardwareLabel string `json:"hardware_label"`
	ChainID       int    `json:"chain_id"`
}

type SignerChallengeResponse struct {
	Signer           VaultSigner `json:"signer"`
	ChallengeMessage string      `json:"challenge_message"`
	Nonce            string      `json:"nonce"`
	ExpiresAt        time.Time   `json:"expires_at"`
}

type VerifySignerInput struct {
	Signature string `json:"signature"`
}

type DeployVaultInput struct {
	ChainID          int    `json:"chain_id"`
	VaultAddress     string `json:"vault_address"`
	SafeVersion      string `json:"safe_version"`
	DeploymentTxHash string `json:"deployment_tx_hash"`
	Threshold        int    `json:"threshold"`
}

type VaultBalanceResponse struct {
	VaultID      uuid.UUID `json:"vault_id"`
	VaultAddress string    `json:"vault_address"`
	ChainID      int       `json:"chain_id"`
	ETHBalance   string    `json:"eth_balance"`
	USDCBalance  string    `json:"usdc_balance"`
	Source       string    `json:"source"`
	CheckedAt    time.Time `json:"checked_at"`
	RPCError     *string   `json:"rpc_error,omitempty"`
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

type GenerateDocumentInput struct {
	DocType string `json:"doc_type"`
}

type VerifyDocumentResponse struct {
	DocumentID     uuid.UUID `json:"document_id"`
	DocType        string    `json:"doc_type"`
	Version        int       `json:"version"`
	ExpectedSHA256 string    `json:"expected_sha256"`
	ActualSHA256   string    `json:"actual_sha256"`
	Verified       bool      `json:"verified"`
	SizeBytes      int       `json:"size_bytes"`
	CheckedAt      time.Time `json:"checked_at"`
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

type ScheduleCheckInInput struct {
	VaultSignerID uuid.UUID  `json:"vault_signer_id"`
	DueAt         *time.Time `json:"due_at,omitempty"`
}

type CheckInChallengeResponse struct {
	CheckIn             CheckIn   `json:"check_in"`
	ChallengeMessage    string    `json:"challenge_message"`
	Nonce               string    `json:"nonce"`
	ExpiresAt           time.Time `json:"expires_at"`
	SignerWalletAddress string    `json:"signer_wallet_address"`
	SignerRole          string    `json:"signer_role"`
}

type VerifyCheckInInput struct {
	Signature string `json:"signature"`
}

type VerifyCheckInResponse struct {
	CheckIn     CheckIn  `json:"check_in"`
	NextCheckIn *CheckIn `json:"next_check_in,omitempty"`
	CaseStatus  string   `json:"case_status"`
}

type CheckInSweepResult struct {
	CheckedAt       time.Time `json:"checked_at"`
	MarkedOverdue   int       `json:"marked_overdue"`
	CasesFlaggedDue int       `json:"cases_flagged_due"`
}

type BillingPlan struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	MonthlyCents       int    `json:"monthly_cents"`
	PerCaseCents       int    `json:"per_case_cents"`
	EstimatedTotalCents int   `json:"estimated_total_cents"`
	Description        string `json:"description"`
	Recommended        bool   `json:"recommended"`
}

type BillingSummaryResponse struct {
	FirmID             uuid.UUID     `json:"firm_id"`
	FirmName           string        `json:"firm_name"`
	BillingEnabled     bool          `json:"billing_enabled"`
	Mode               string        `json:"mode"`
	SubscriptionStatus string        `json:"subscription_status"`
	HasStripeCustomer  bool          `json:"has_stripe_customer"`
	ActiveBillableCases int          `json:"active_billable_cases"`
	Plans              []BillingPlan `json:"plans"`
}

type CreateCheckoutSessionInput struct {
	Plan string `json:"plan"`
}

type CheckoutSessionResponse struct {
	CheckoutURL string `json:"checkout_url"`
	SessionID   string `json:"session_id"`
	Plan        string `json:"plan"`
}

type PortalSessionResponse struct {
	PortalURL string `json:"portal_url"`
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
	Invitations    []CaseInvitation     `json:"invitations"`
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
