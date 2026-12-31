package store

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/ethverify"
)

type MemorySandboxStore struct {
	mu               sync.RWMutex
	firms            map[uuid.UUID]domain.Firm
	cases            map[uuid.UUID]domain.TrustCase
	invitations      map[uuid.UUID][]domain.CaseInvitation
	vaults           map[uuid.UUID][]domain.Vault
	signers          map[uuid.UUID][]domain.VaultSigner
	signerChallenges map[uuid.UUID]pendingChallenge
	assetInventory   map[uuid.UUID][]domain.AssetInventoryItem
	documents        map[uuid.UUID][]domain.Document
	checkIns         map[uuid.UUID][]domain.CheckIn
	auditLogs        []domain.AuditLog
}

type pendingChallenge struct {
	nonce     string
	expiresAt time.Time
}

func ptr[T any](v T) *T { return &v }

func NewMemorySandboxStore() *MemorySandboxStore {
	s := &MemorySandboxStore{
		firms:            make(map[uuid.UUID]domain.Firm),
		cases:            make(map[uuid.UUID]domain.TrustCase),
		invitations:      make(map[uuid.UUID][]domain.CaseInvitation),
		vaults:           make(map[uuid.UUID][]domain.Vault),
		signers:          make(map[uuid.UUID][]domain.VaultSigner),
		signerChallenges: make(map[uuid.UUID]pendingChallenge),
		assetInventory:   make(map[uuid.UUID][]domain.AssetInventoryItem),
		documents:        make(map[uuid.UUID][]domain.Document),
		checkIns:         make(map[uuid.UUID][]domain.CheckIn),
	}
	s.seed()
	return s
}

func (s *MemorySandboxStore) Mode() string { return "sandbox" }

func (s *MemorySandboxStore) seed() {
	now := time.Now().UTC().Truncate(time.Second)

	apexID := uuid.MustParse("aaaa1111-1111-4111-8111-111111111101")
	harborID := uuid.MustParse("bbbb2222-2222-4222-8222-222222222202")
	attorneyID := uuid.MustParse("11111111-1111-1111-1111-111111111101")

	s.firms[apexID] = domain.Firm{
		ID:                 apexID,
		Name:               "Apex Estate Counsel LLP",
		Slug:               "apex-estate-counsel",
		BrandPrimaryColor:  "#0F766E",
		JurisdictionState:  ptr("TX"),
		SubscriptionStatus: "active",
		CreatedAt:          now.AddDate(0, -4, 0),
		UpdatedAt:          now.AddDate(0, 0, -2),
	}
	s.firms[harborID] = domain.Firm{
		ID:                 harborID,
		Name:               "Harbor Trust & Fiduciary",
		Slug:               "harbor-trust-fiduciary",
		BrandPrimaryColor:  "#1D4ED8",
		JurisdictionState:  ptr("WY"),
		SubscriptionStatus: "active",
		CreatedAt:          now.AddDate(0, -2, 0),
		UpdatedAt:          now.AddDate(0, 0, -1),
	}

	// Case 1: Active Grantor-Majority 2-of-3 Safe on Base Sepolia (Apex)
	vanceCaseID := uuid.MustParse("cccc1111-1111-4111-8111-000000000001")
	vanceVaultID := uuid.MustParse("dddd1111-1111-4111-8111-000000000001")
	baseSepolia := 84532
	vanceAddr := "0x71C7656EC7ab88b098defB751B7401B5f6d8976F"
	nextCheckIn := now.AddDate(0, 9, 12)

	s.cases[vanceCaseID] = domain.TrustCase{
		ID:              vanceCaseID,
		FirmID:          apexID,
		AttorneyID:      ptr(attorneyID),
		TrustName:       "The Vance Family Revocable Trust",
		GoverningState:  "TX",
		KeyTopology:     domain.TopologyGrantorMajority,
		Status:          domain.CaseStatusActive,
		SignerCount:     3,
		VerifiedSigners: 3,
		VaultAddress:    ptr(vanceAddr),
		ChainID:         ptr(baseSepolia),
		ClientEmail:     ptr("evelyn.vance@example.com"),
		NextCheckInAt:   ptr(nextCheckIn),
		CreatedAt:       now.AddDate(0, -3, -10),
		UpdatedAt:       now.AddDate(0, 0, -3),
	}

	s.invitations[vanceCaseID] = []domain.CaseInvitation{
		{
			ID:              uuid.New(),
			FirmID:          apexID,
			TrustCaseID:     vanceCaseID,
			InvitedByUserID: ptr(attorneyID),
			Email:           "evelyn.vance@example.com",
			Role:            domain.RoleClient,
			TokenHash:       HashInviteToken("seeded-accepted-vance-client"),
			ExpiresAt:       now.AddDate(0, -2, -20),
			AcceptedAt:      ptr(now.AddDate(0, -3, -8)),
			CreatedAt:       now.AddDate(0, -3, -9),
		},
	}

	s.vaults[vanceCaseID] = []domain.Vault{
		{
			ID:               vanceVaultID,
			FirmID:           apexID,
			TrustCaseID:      vanceCaseID,
			ChainFamily:      "evm",
			ChainID:          ptr(baseSepolia),
			VaultAddress:     vanceAddr,
			SafeVersion:      ptr("1.4.1"),
			DeploymentTxHash: ptr("0x8b4c5e9f1a2d3c4b5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d"),
			Threshold:        2,
			SignerCount:      3,
			IsVerified:       true,
			CreatedAt:        now.AddDate(0, -3, 0),
			UpdatedAt:        now.AddDate(0, -3, 0),
		},
	}

	grantorPrimaryID := uuid.MustParse("eeee1111-1111-4111-8111-000000000001")
	s.signers[vanceCaseID] = []domain.VaultSigner{
		{
			ID:            grantorPrimaryID,
			FirmID:        apexID,
			VaultID:       vanceVaultID,
			SignerRole:    "grantor_primary",
			SignerType:    "hardware_wallet",
			WalletAddress: "0xA1B2c3D4e5F60718293A4b5C6d7E8f9012345678",
			HardwareLabel: ptr("Ledger Flex — Daily"),
			EncryptedLocationHint: &domain.EncryptedEnvelope{
				Version:    1,
				Alg:        "AES-256-GCM",
				KDF:        "PBKDF2-SHA256",
				Iterations: 600000,
				Salt:       "a1B2c3D4e5F6g7H8i9J0kA==",
				IV:         "dT5wY1zH3jF6mN8p",
				Ciphertext: "U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQgKEdyYW50b3IgUHJpbWFyeSk=",
			},
			VerificationSignature: ptr("0x9d3f...e41b"),
			VerifiedAt:            ptr(now.AddDate(0, -3, 0)),
			CreatedAt:             now.AddDate(0, -3, -2),
		},
		{
			ID:            uuid.MustParse("eeee1111-1111-4111-8111-000000000002"),
			FirmID:        apexID,
			VaultID:       vanceVaultID,
			SignerRole:    "grantor_backup",
			SignerType:    "hardware_wallet",
			WalletAddress: "0xB2C3d4E5f60718293A4b5C6d7E8f901234567890",
			HardwareLabel: ptr("Trezor Safe 5 — Estate Backup"),
			EncryptedLocationHint: &domain.EncryptedEnvelope{
				Version:    1,
				Alg:        "AES-256-GCM",
				KDF:        "PBKDF2-SHA256",
				Iterations: 600000,
				Salt:       "mN4bV7cX2zL9qP1wE3rT5Q==",
				IV:         "rK8jH5gF3dS6pL9m",
				Ciphertext: "U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQgKEJhbmsgU2FmZSBEZXBvc2l0IEJveCk=",
			},
			VerificationSignature: ptr("0x4a7c...882d"),
			VerifiedAt:            ptr(now.AddDate(0, -3, 0)),
			CreatedAt:             now.AddDate(0, -3, -2),
		},
		{
			ID:            uuid.MustParse("eeee1111-1111-4111-8111-000000000003"),
			FirmID:        apexID,
			VaultID:       vanceVaultID,
			SignerRole:    "successor_trustee",
			SignerType:    "hardware_wallet",
			WalletAddress: "0xC3D4e5F60718293A4b5C6d7E8f90123456789012",
			HardwareLabel: ptr("Ledger Stax — Successor Trustee"),
			EncryptedLocationHint: &domain.EncryptedEnvelope{
				Version:    1,
				Alg:        "AES-256-GCM",
				KDF:        "PBKDF2-SHA256",
				Iterations: 600000,
				Salt:       "qW3eR5tY7uI9oP1aS2dF4g==",
				IV:         "zX2cV4bN6mK8jH1g",
				Ciphertext: "U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQgKFN1Y2Nlc3NvciBLZXkp",
			},
			VerificationSignature: ptr("0x1f0a...c95e"),
			VerifiedAt:            ptr(now.AddDate(0, -3, 0)),
			CreatedAt:             now.AddDate(0, -3, -1),
		},
	}

	s.assetInventory[vanceCaseID] = []domain.AssetInventoryItem{
		{
			ID:                 uuid.New(),
			FirmID:             apexID,
			TrustCaseID:        vanceCaseID,
			AssetCategory:      "exchange_account",
			InstitutionOrLabel: "Coinbase Prime Custody",
			PublicIdentifier:   ptr("acct_••••_8492"),
			NetworkHint:        ptr("Ethereum / USDC"),
			CreatedAt:          now.AddDate(0, -3, -4),
			UpdatedAt:          now.AddDate(0, -3, -4),
		},
		{
			ID:                 uuid.New(),
			FirmID:             apexID,
			TrustCaseID:        vanceCaseID,
			AssetCategory:      "hardware_wallet",
			InstitutionOrLabel: "Coldcard Mk4 (Legacy BTC)",
			PublicIdentifier:   ptr("bc1qxy2kgdygjrsqtzq2n0yrf2493p83kkfjhx0wlh"),
			NetworkHint:        ptr("Bitcoin (Phase 2 descriptor planned)"),
			EncryptedNotes: &domain.EncryptedEnvelope{
				Version:    1,
				Alg:        "AES-256-GCM",
				KDF:        "PBKDF2-SHA256",
				Iterations: 600000,
				Salt:       "aS1dF2gH3jK4lP5oQ6wE7A==",
				IV:         "pO9iU8yT7rE6wQ5a",
				Ciphertext: "RW5jcnlwdGVkIG5vdGVzIGZvciBsZWdhY3kgQlRDIGNvbGQgc3RvcmFnZQ==",
			},
			CreatedAt: now.AddDate(0, -3, -3),
			UpdatedAt: now.AddDate(0, -3, -3),
		},
	}

	s.documents[vanceCaseID] = []domain.Document{
		{
			ID:                uuid.New(),
			FirmID:            apexID,
			TrustCaseID:       vanceCaseID,
			DocType:           "digital_asset_schedule",
			StoragePath:       "sandbox/apex/vance/exhibit-a-v1.pdf",
			SHA256Hash:        "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
			Version:           1,
			GeneratedByUserID: ptr(attorneyID),
			GeneratedAt:       now.AddDate(0, -2, -25),
		},
		{
			ID:                uuid.New(),
			FirmID:            apexID,
			TrustCaseID:       vanceCaseID,
			DocType:           "letter_of_instruction",
			StoragePath:       "sandbox/apex/vance/letter-of-instruction-v1.pdf",
			SHA256Hash:        "4e07408562bedb8b60ce05c1decfe3ad16b72230967de01f640b7e4729b49fce",
			Version:           1,
			GeneratedByUserID: ptr(attorneyID),
			GeneratedAt:       now.AddDate(0, -2, -25),
		},
		{
			ID:                uuid.New(),
			FirmID:            apexID,
			TrustCaseID:       vanceCaseID,
			DocType:           "sovereign_recovery_kit",
			StoragePath:       "sandbox/apex/vance/sovereign-recovery-kit-v1.pdf",
			SHA256Hash:        "6b86b273ff34fce19d6b804eff5a3f5747ada4eaa22f1d49c01e52ddb7875b4b",
			Version:           1,
			GeneratedByUserID: ptr(attorneyID),
			GeneratedAt:       now.AddDate(0, -2, -25),
		},
	}

	s.checkIns[vanceCaseID] = []domain.CheckIn{
		{
			ID:            uuid.New(),
			FirmID:        apexID,
			TrustCaseID:   vanceCaseID,
			VaultSignerID: grantorPrimaryID,
			DueAt:         nextCheckIn,
			Status:        "pending",
			CreatedAt:     now.AddDate(0, -2, -25),
		},
	}

	// Case 2: Vault Pending (Apex) — seeded pending vault with 2 verified signers
	// so users can verify the 3rd signer via EIP-191 and deploy a 2-of-3 Safe.
	okonkwoCaseID := uuid.MustParse("cccc1111-1111-4111-8111-000000000002")
	okonkwoVaultID := uuid.MustParse("dddd1111-1111-4111-8111-000000000002")
	s.cases[okonkwoCaseID] = domain.TrustCase{
		ID:              okonkwoCaseID,
		FirmID:          apexID,
		AttorneyID:      ptr(attorneyID),
		TrustName:       "The Okonkwo Digital Asset Trust",
		GoverningState:  "DE",
		KeyTopology:     domain.TopologyGrantorMajority,
		Status:          domain.CaseStatusVaultPending,
		SignerCount:     3,
		VerifiedSigners: 2,
		ChainID:         ptr(baseSepolia),
		ClientEmail:     ptr("chidi.okonkwo@example.com"),
		CreatedAt:       now.AddDate(0, -1, -5),
		UpdatedAt:       now.AddDate(0, 0, -5),
	}
	s.vaults[okonkwoCaseID] = []domain.Vault{
		{
			ID:           okonkwoVaultID,
			FirmID:       apexID,
			TrustCaseID:  okonkwoCaseID,
			ChainFamily:  "evm",
			ChainID:      ptr(baseSepolia),
			VaultAddress: "pending-safe-cccc1111",
			SafeVersion:  ptr("1.4.1"),
			Threshold:    2,
			SignerCount:  3,
			IsVerified:   false,
			CreatedAt:    now.AddDate(0, -1, -4),
			UpdatedAt:    now.AddDate(0, 0, -5),
		},
	}
	s.signers[okonkwoCaseID] = []domain.VaultSigner{
		{
			ID:                    uuid.MustParse("eeee2222-2222-4222-8222-000000000001"),
			FirmID:                apexID,
			VaultID:               okonkwoVaultID,
			SignerRole:            "grantor_primary",
			SignerType:            "hardware_wallet",
			WalletAddress:         "0x1111111111111111111111111111111111111111",
			HardwareLabel:         ptr("Ledger Flex — Daily"),
			VerificationSignature: ptr("0xseed...0001"),
			VerifiedAt:            ptr(now.AddDate(0, -1, -3)),
			CreatedAt:             now.AddDate(0, -1, -4),
		},
		{
			ID:                    uuid.MustParse("eeee2222-2222-4222-8222-000000000002"),
			FirmID:                apexID,
			VaultID:               okonkwoVaultID,
			SignerRole:            "grantor_backup",
			SignerType:            "hardware_wallet",
			WalletAddress:         "0x2222222222222222222222222222222222222222",
			HardwareLabel:         ptr("Trezor Safe 5 — Bank Box"),
			VerificationSignature: ptr("0xseed...0002"),
			VerifiedAt:            ptr(now.AddDate(0, 0, -5)),
			CreatedAt:             now.AddDate(0, -1, -4),
		},
	}

	// Case 3: Onboarding (Apex)
	chenCaseID := uuid.MustParse("cccc1111-1111-4111-8111-000000000003")
	s.cases[chenCaseID] = domain.TrustCase{
		ID:              chenCaseID,
		FirmID:          apexID,
		AttorneyID:      ptr(attorneyID),
		TrustName:       "The Chen Family Living Trust",
		GoverningState:  "TX",
		KeyTopology:     domain.TopologyCollaborativeAdvisor,
		Status:          domain.CaseStatusOnboarding,
		SignerCount:     3,
		VerifiedSigners: 0,
		ClientEmail:     ptr("mei.chen@example.com"),
		CreatedAt:       now.AddDate(0, 0, -12),
		UpdatedAt:       now.AddDate(0, 0, -1),
	}
	s.invitations[chenCaseID] = []domain.CaseInvitation{
		{
			ID:              uuid.New(),
			FirmID:          apexID,
			TrustCaseID:     chenCaseID,
			InvitedByUserID: ptr(attorneyID),
			Email:           "daniel.chen@example.com",
			Role:            domain.RoleSuccessor,
			TokenHash:       HashInviteToken("seeded-pending-chen-successor"),
			ExpiresAt:       now.AddDate(0, 0, 7),
			CreatedAt:       now.AddDate(0, 0, -1),
		},
	}

	// Case 4: Separate Tenant — Harbor Trust & Fiduciary (Wyoming)
	mercerCaseID := uuid.MustParse("cccc2222-2222-4222-8222-000000000001")
	mercerVaultID := uuid.MustParse("dddd2222-2222-4222-8222-000000000001")
	mercerAddr := "0x99F14A22b18d7E031A9d6B5C4E3F2a1B0c9D8E7F"
	mercerNextCheckIn := now.AddDate(0, 6, 4)
	s.cases[mercerCaseID] = domain.TrustCase{
		ID:              mercerCaseID,
		FirmID:          harborID,
		TrustName:       "The Mercer Dynasty Trust",
		GoverningState:  "WY",
		KeyTopology:     domain.TopologyGrantorMajority,
		Status:          domain.CaseStatusActive,
		SignerCount:     3,
		VerifiedSigners: 3,
		VaultAddress:    ptr(mercerAddr),
		ChainID:         ptr(8453),
		ClientEmail:     ptr("arthur.mercer@example.com"),
		NextCheckInAt:   ptr(mercerNextCheckIn),
		CreatedAt:       now.AddDate(0, -1, -20),
		UpdatedAt:       now.AddDate(0, 0, -2),
	}
	s.vaults[mercerCaseID] = []domain.Vault{
		{
			ID:               mercerVaultID,
			FirmID:           harborID,
			TrustCaseID:      mercerCaseID,
			ChainFamily:      "evm",
			ChainID:          ptr(8453),
			VaultAddress:     mercerAddr,
			SafeVersion:      ptr("1.4.1"),
			DeploymentTxHash: ptr("0x7a6b5c4d3e2f1a0b9c8d7e6f5a4b3c2d1e0f9a8b7c6d5e4f3a2b1c0d9e8f7a6b"),
			Threshold:        2,
			SignerCount:      3,
			IsVerified:       true,
			CreatedAt:        now.AddDate(0, -1, -18),
			UpdatedAt:        now.AddDate(0, -1, -18),
		},
	}
	s.signers[mercerCaseID] = []domain.VaultSigner{
		{
			ID:            uuid.MustParse("eeee3333-3333-4333-8333-000000000001"),
			FirmID:        harborID,
			VaultID:       mercerVaultID,
			SignerRole:    "grantor_primary",
			SignerType:    "hardware_wallet",
			WalletAddress: "0x4444444444444444444444444444444444444444",
			HardwareLabel: ptr("Ledger Flex — Primary"),
			EncryptedLocationHint: &domain.EncryptedEnvelope{
				Version:    1,
				Alg:        "AES-256-GCM",
				KDF:        "PBKDF2-SHA256",
				Iterations: 600000,
				Salt:       "b2C3d4E5f6G7h8I9j0K1lA==",
				IV:         "eU6xZ2aI4kG7nO9q",
				Ciphertext: "U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQgKEhhcmJvciBLZXkgMSk=",
			},
			VerificationSignature: ptr("0xaa11...bb22"),
			VerifiedAt:            ptr(now.AddDate(0, -1, -18)),
			CreatedAt:             now.AddDate(0, -1, -19),
		},
		{
			ID:            uuid.MustParse("eeee3333-3333-4333-8333-000000000002"),
			FirmID:        harborID,
			VaultID:       mercerVaultID,
			SignerRole:    "grantor_backup",
			SignerType:    "hardware_wallet",
			WalletAddress: "0x5555555555555555555555555555555555555555",
			HardwareLabel: ptr("Trezor Safe 5 — Wyoming Vault"),
			EncryptedLocationHint: &domain.EncryptedEnvelope{
				Version:    1,
				Alg:        "AES-256-GCM",
				KDF:        "PBKDF2-SHA256",
				Iterations: 600000,
				Salt:       "c3D4e5F6g7H8i9J0k1L2mA==",
				IV:         "fV7yA3bJ5lH8oP0r",
				Ciphertext: "U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQgKEhhcmJvciBLZXkgMik=",
			},
			VerificationSignature: ptr("0xcc33...dd44"),
			VerifiedAt:            ptr(now.AddDate(0, -1, -18)),
			CreatedAt:             now.AddDate(0, -1, -19),
		},
		{
			ID:            uuid.MustParse("eeee3333-3333-4333-8333-000000000003"),
			FirmID:        harborID,
			VaultID:       mercerVaultID,
			SignerRole:    "successor_trustee",
			SignerType:    "hardware_wallet",
			WalletAddress: "0x6666666666666666666666666666666666666666",
			HardwareLabel: ptr("Ledger Stax — Successor"),
			EncryptedLocationHint: &domain.EncryptedEnvelope{
				Version:    1,
				Alg:        "AES-256-GCM",
				KDF:        "PBKDF2-SHA256",
				Iterations: 600000,
				Salt:       "d4E5f6G7h8I9j0K1l2M3nA==",
				IV:         "gW8zB4cK6mI9pQ1s",
				Ciphertext: "U2VydmVyLWJsaW5kIEFFUy0yNTYtR0NNIGNpcGhlcnRleHQgKEhhcmJvciBLZXkgMyk=",
			},
			VerificationSignature: ptr("0xee55...ff66"),
			VerifiedAt:            ptr(now.AddDate(0, -1, -18)),
			CreatedAt:             now.AddDate(0, -1, -19),
		},
	}
	s.documents[mercerCaseID] = []domain.Document{
		{
			ID:          uuid.New(),
			FirmID:      harborID,
			TrustCaseID: mercerCaseID,
			DocType:     "digital_asset_schedule",
			StoragePath: "sandbox/harbor/mercer/exhibit-a-v1.pdf",
			SHA256Hash:  "2c26b46b68ffc68ff99b453c1d30413413422d706483bfa0f98a5e886266e7ae",
			Version:     1,
			GeneratedAt: now.AddDate(0, -1, -17),
		},
	}

	s.auditLogs = []domain.AuditLog{
		{
			ID:          uuid.New(),
			FirmID:      apexID,
			TrustCaseID: ptr(vanceCaseID),
			ActorUserID: ptr(attorneyID),
			Action:      "schedule.exported",
			Metadata:    map[string]any{"doc_type": "sovereign_recovery_kit", "version": 1},
			CreatedAt:   now.AddDate(0, -2, -25),
		},
		{
			ID:          uuid.New(),
			FirmID:      apexID,
			TrustCaseID: ptr(vanceCaseID),
			ActorUserID: ptr(attorneyID),
			Action:      "vault.created",
			Metadata:    map[string]any{"chain_id": baseSepolia, "threshold": 2, "signer_count": 3, "platform_keys_held": 0},
			CreatedAt:   now.AddDate(0, -3, 0),
		},
		{
			ID:          uuid.New(),
			FirmID:      apexID,
			TrustCaseID: ptr(okonkwoCaseID),
			ActorUserID: ptr(attorneyID),
			Action:      "signer.verified",
			Metadata:    map[string]any{"signer_role": "grantor_backup", "method": "eip191"},
			CreatedAt:   now.AddDate(0, 0, -5),
		},
		{
			ID:          uuid.New(),
			FirmID:      apexID,
			TrustCaseID: ptr(chenCaseID),
			ActorUserID: ptr(attorneyID),
			Action:      "trust_case.created",
			Metadata:    map[string]any{"governing_state": "TX", "key_topology": domain.TopologyCollaborativeAdvisor},
			CreatedAt:   now.AddDate(0, 0, -12),
		},
		{
			ID:          uuid.New(),
			FirmID:      harborID,
			TrustCaseID: ptr(mercerCaseID),
			Action:      "vault.created",
			Metadata:    map[string]any{"chain_id": 8453, "threshold": 2, "signer_count": 3, "platform_keys_held": 0},
			CreatedAt:   now.AddDate(0, -1, -18),
		},
	}
}

func (s *MemorySandboxStore) ListFirms(_ context.Context) ([]domain.Firm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.Firm, 0, len(s.firms))
	for _, f := range s.firms {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (s *MemorySandboxStore) GetFirmByID(_ context.Context, firmID uuid.UUID) (domain.Firm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	f, ok := s.firms[firmID]
	if !ok {
		return domain.Firm{}, ErrNotFound
	}
	return f, nil
}

func (s *MemorySandboxStore) GetFirmBySlug(_ context.Context, slug string) (domain.Firm, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, f := range s.firms {
		if f.Slug == slug {
			return f, nil
		}
	}
	return domain.Firm{}, ErrNotFound
}

func (s *MemorySandboxStore) ListTrustCases(_ context.Context, firmID uuid.UUID) ([]domain.TrustCase, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]domain.TrustCase, 0)
	for _, tc := range s.cases {
		if tc.FirmID == firmID {
			out = append(out, tc)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt.After(out[j].UpdatedAt) })
	return out, nil
}

func (s *MemorySandboxStore) GetTrustCaseDetail(_ context.Context, firmID, caseID uuid.UUID) (domain.TrustCaseDetail, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.TrustCaseDetail{}, ErrNotFound
	}

	caseLogs := make([]domain.AuditLog, 0)
	for _, l := range s.auditLogs {
		if l.FirmID == firmID && l.TrustCaseID != nil && *l.TrustCaseID == caseID {
			caseLogs = append(caseLogs, l)
		}
	}
	sort.Slice(caseLogs, func(i, j int) bool { return caseLogs[i].CreatedAt.After(caseLogs[j].CreatedAt) })

	invites := make([]domain.CaseInvitation, len(s.invitations[caseID]))
	copy(invites, s.invitations[caseID])
	sort.Slice(invites, func(i, j int) bool { return invites[i].CreatedAt.After(invites[j].CreatedAt) })

	signers := make([]domain.VaultSigner, len(s.signers[caseID]))
	copy(signers, s.signers[caseID])

	assets := make([]domain.AssetInventoryItem, len(s.assetInventory[caseID]))
	copy(assets, s.assetInventory[caseID])

	return domain.TrustCaseDetail{
		TrustCase:      tc,
		Invitations:    invites,
		Vaults:         nonNil(s.vaults[caseID]),
		Signers:        signers,
		AssetInventory: assets,
		Documents:      nonNil(s.documents[caseID]),
		CheckIns:       nonNil(s.checkIns[caseID]),
		AuditLogs:      caseLogs,
	}, nil
}

func nonNil[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}

func (s *MemorySandboxStore) CreateTrustCase(_ context.Context, firmID, actorUserID uuid.UUID, input domain.CreateTrustCaseInput) (domain.TrustCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.firms[firmID]; !ok {
		return domain.TrustCase{}, ErrNotFound
	}

	now := time.Now().UTC()
	topology := input.KeyTopology
	if topology == "" {
		topology = domain.TopologyGrantorMajority
	}

	var clientEmail *string
	if e := strings.TrimSpace(input.ClientEmail); e != "" {
		clientEmail = &e
	}

	tc := domain.TrustCase{
		ID:              uuid.New(),
		FirmID:          firmID,
		AttorneyID:      ptr(actorUserID),
		TrustName:       strings.TrimSpace(input.TrustName),
		GoverningState:  strings.ToUpper(strings.TrimSpace(input.GoverningState)),
		KeyTopology:     topology,
		Status:          domain.CaseStatusDraft,
		SignerCount:     3,
		VerifiedSigners: 0,
		ClientEmail:     clientEmail,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	s.cases[tc.ID] = tc

	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(tc.ID),
		ActorUserID: ptr(actorUserID),
		Action:      "trust_case.created",
		Metadata: map[string]any{
			"governing_state":    tc.GoverningState,
			"key_topology":       tc.KeyTopology,
			"platform_keys_held": 0,
		},
		CreatedAt: now,
	})

	return tc, nil
}

func (s *MemorySandboxStore) UpdateTrustCaseStatus(_ context.Context, firmID, caseID, actorUserID uuid.UUID, nextStatus string) (domain.TrustCase, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.TrustCase{}, ErrNotFound
	}
	if !domain.ValidateStatusTransition(tc.Status, nextStatus) {
		return domain.TrustCase{}, ErrInvalidTransition
	}
	hasVerified := false
	for _, v := range s.vaults[caseID] {
		if v.IsVerified {
			hasVerified = true
			break
		}
	}
	if nextStatus == domain.CaseStatusVaultPending && len(s.signers[caseID]) == 0 {
		return domain.TrustCase{}, ErrSignersRequired
	}
	if tc.Status == domain.CaseStatusVaultPending && nextStatus == domain.CaseStatusOnboarding && hasVerified {
		return domain.TrustCase{}, ErrVaultAlreadyDeployed
	}
	if (nextStatus == domain.CaseStatusActive || nextStatus == domain.CaseStatusCheckInDue || nextStatus == domain.CaseStatusTriggered) && !hasVerified {
		return domain.TrustCase{}, ErrVaultNotVerified
	}

	prev := tc.Status
	now := time.Now().UTC()
	tc.Status = nextStatus
	tc.UpdatedAt = now
	s.cases[caseID] = tc

	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(tc.ID),
		ActorUserID: ptr(actorUserID),
		Action:      "trust_case.status_changed",
		Metadata:    map[string]any{"from": prev, "to": nextStatus},
		CreatedAt:   now,
	})
	return tc, nil
}

func (s *MemorySandboxStore) CreateInvitation(_ context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.CreateInvitationInput) (domain.CaseInvitation, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.CaseInvitation{}, "", ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived || tc.Status == domain.CaseStatusTriggered {
		return domain.CaseInvitation{}, "", ErrCaseLocked
	}

	rawToken, tokenHash, err := GenerateInviteToken()
	if err != nil {
		return domain.CaseInvitation{}, "", err
	}

	now := time.Now().UTC()
	inv := domain.CaseInvitation{
		ID:              uuid.New(),
		FirmID:          firmID,
		TrustCaseID:     caseID,
		InvitedByUserID: ptr(actorUserID),
		Email:           strings.ToLower(strings.TrimSpace(input.Email)),
		Role:            input.Role,
		TokenHash:       tokenHash,
		ExpiresAt:       now.Add(7 * 24 * time.Hour),
		CreatedAt:       now,
	}
	s.invitations[caseID] = append(s.invitations[caseID], inv)

	// Automatically move a draft case into onboarding when the first invite goes out.
	if tc.Status == domain.CaseStatusDraft {
		tc.Status = domain.CaseStatusOnboarding
		tc.UpdatedAt = now
		s.cases[caseID] = tc
	}

	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(caseID),
		ActorUserID: ptr(actorUserID),
		Action:      "invitation.created",
		Metadata: map[string]any{
			"role":       inv.Role,
			"expires_at": inv.ExpiresAt.Format(time.RFC3339),
		},
		CreatedAt: now,
	})
	return inv, rawToken, nil
}

func (s *MemorySandboxStore) GetInvitationPreviewByToken(_ context.Context, rawToken string) (domain.InvitationPreview, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	targetHash := HashInviteToken(rawToken)
	for caseID, list := range s.invitations {
		for _, inv := range list {
			if inv.TokenHash == targetHash {
				tc := s.cases[caseID]
				firm := s.firms[inv.FirmID]
				return domain.InvitationPreview{
					FirmName:          firm.Name,
					FirmSlug:          firm.Slug,
					BrandPrimaryColor: firm.BrandPrimaryColor,
					TrustName:         tc.TrustName,
					GoverningState:    tc.GoverningState,
					Role:              inv.Role,
					Email:             inv.Email,
					ExpiresAt:         inv.ExpiresAt,
					AcceptedAt:        inv.AcceptedAt,
				}, nil
			}
		}
	}
	return domain.InvitationPreview{}, ErrNotFound
}

func (s *MemorySandboxStore) AcceptInvitation(_ context.Context, rawToken, fullName string) (domain.AcceptInvitationResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	targetHash := HashInviteToken(rawToken)
	now := time.Now().UTC()
	for caseID, list := range s.invitations {
		for idx, inv := range list {
			if inv.TokenHash != targetHash {
				continue
			}
			if inv.AcceptedAt != nil {
				return domain.AcceptInvitationResponse{}, ErrInvitationUsed
			}
			if now.After(inv.ExpiresAt) {
				return domain.AcceptInvitationResponse{}, ErrInvitationExpired
			}

			inv.AcceptedAt = ptr(now)
			s.invitations[caseID][idx] = inv

			firm := s.firms[inv.FirmID]
			s.auditLogs = append(s.auditLogs, domain.AuditLog{
				ID:          uuid.New(),
				FirmID:      inv.FirmID,
				TrustCaseID: ptr(caseID),
				Action:      "invitation.accepted",
				Metadata: map[string]any{
					"role":      inv.Role,
					"full_name": strings.TrimSpace(fullName),
				},
				CreatedAt: now,
			})
			return domain.AcceptInvitationResponse{
				Invitation:  inv,
				TrustCaseID: caseID,
				FirmSlug:    firm.Slug,
				Role:        inv.Role,
			}, nil
		}
	}
	return domain.AcceptInvitationResponse{}, ErrNotFound
}

func (s *MemorySandboxStore) AddAssetInventory(_ context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.CreateAssetInventoryInput) (domain.AssetInventoryItem, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.AssetInventoryItem{}, ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived {
		return domain.AssetInventoryItem{}, ErrCaseLocked
	}
	if input.EncryptedNotes != nil {
		if err := domain.ValidateEncryptedEnvelope(input.EncryptedNotes); err != nil {
			return domain.AssetInventoryItem{}, err
		}
	}

	now := time.Now().UTC()
	var pubID, netHint *string
	if v := strings.TrimSpace(input.PublicIdentifier); v != "" {
		pubID = &v
	}
	if v := strings.TrimSpace(input.NetworkHint); v != "" {
		netHint = &v
	}

	item := domain.AssetInventoryItem{
		ID:                 uuid.New(),
		FirmID:             firmID,
		TrustCaseID:        caseID,
		AssetCategory:      input.AssetCategory,
		InstitutionOrLabel: strings.TrimSpace(input.InstitutionOrLabel),
		PublicIdentifier:   pubID,
		NetworkHint:        netHint,
		EncryptedNotes:     input.EncryptedNotes,
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	s.assetInventory[caseID] = append(s.assetInventory[caseID], item)

	tc.UpdatedAt = now
	s.cases[caseID] = tc

	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(caseID),
		ActorUserID: ptr(actorUserID),
		Action:      "asset_inventory.added",
		Metadata: map[string]any{
			"asset_category":      item.AssetCategory,
			"has_encrypted_notes": item.EncryptedNotes != nil,
		},
		CreatedAt: now,
	})
	return item, nil
}

func (s *MemorySandboxStore) DeleteAssetInventory(_ context.Context, firmID, caseID, assetID, actorUserID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived || tc.Status == domain.CaseStatusTriggered {
		return ErrCaseLocked
	}

	items := s.assetInventory[caseID]
	for idx, it := range items {
		if it.ID == assetID && it.FirmID == firmID {
			s.assetInventory[caseID] = append(items[:idx], items[idx+1:]...)
			now := time.Now().UTC()
			tc.UpdatedAt = now
			s.cases[caseID] = tc
			s.auditLogs = append(s.auditLogs, domain.AuditLog{
				ID:          uuid.New(),
				FirmID:      firmID,
				TrustCaseID: ptr(caseID),
				ActorUserID: ptr(actorUserID),
				Action:      "asset_inventory.removed",
				Metadata:    map[string]any{"asset_id": assetID.String()},
				CreatedAt:   now,
			})
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemorySandboxStore) UpdateSignerEncryptedHint(_ context.Context, firmID, caseID, signerID, actorUserID uuid.UUID, input domain.UpdateSignerEncryptedHintInput) (domain.VaultSigner, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.VaultSigner{}, ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived {
		return domain.VaultSigner{}, ErrCaseLocked
	}
	if err := domain.ValidateEncryptedEnvelope(input.EncryptedLocationHint); err != nil {
		return domain.VaultSigner{}, err
	}

	signers := s.signers[caseID]
	for idx, sg := range signers {
		if sg.ID == signerID && sg.FirmID == firmID {
			envCopy := *input.EncryptedLocationHint
			sg.EncryptedLocationHint = &envCopy
			signers[idx] = sg
			s.signers[caseID] = signers

			now := time.Now().UTC()
			tc.UpdatedAt = now
			s.cases[caseID] = tc

			s.auditLogs = append(s.auditLogs, domain.AuditLog{
				ID:          uuid.New(),
				FirmID:      firmID,
				TrustCaseID: ptr(caseID),
				ActorUserID: ptr(actorUserID),
				Action:      "signer.encrypted_hint_updated",
				Metadata: map[string]any{
					"signer_role": sg.SignerRole,
					"alg":         envCopy.Alg,
					"kdf":         envCopy.KDF,
					"iterations":  envCopy.Iterations,
				},
				CreatedAt: now,
			})
			return sg, nil
		}
	}
	return domain.VaultSigner{}, ErrNotFound
}

func (s *MemorySandboxStore) IssueSignerChallenge(_ context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.SignerChallengeInput) (domain.SignerChallengeResponse, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.SignerChallengeResponse{}, ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived || tc.Status == domain.CaseStatusTriggered {
		return domain.SignerChallengeResponse{}, ErrCaseLocked
	}
	for _, existingV := range s.vaults[caseID] {
		if existingV.IsVerified {
			return domain.SignerChallengeResponse{}, ErrVaultAlreadyDeployed
		}
	}
	checksumAddr, err := ethverify.NormalizeAddress(input.WalletAddress)
	if err != nil {
		return domain.SignerChallengeResponse{}, ErrInvalidAddress
	}

	chainID := input.ChainID
	if chainID == 0 {
		chainID = 84532
	}
	signerType := strings.TrimSpace(input.SignerType)
	if signerType == "" {
		signerType = "hardware_wallet"
	}

	now := time.Now().UTC()
	var vault domain.Vault
	if len(s.vaults[caseID]) == 0 {
		vault = domain.Vault{
			ID:           uuid.New(),
			FirmID:       firmID,
			TrustCaseID:  caseID,
			ChainFamily:  "evm",
			ChainID:      ptr(chainID),
			VaultAddress: "pending-safe-" + caseID.String()[:8],
			SafeVersion:  ptr("1.4.1"),
			Threshold:    2,
			SignerCount:  3,
			IsVerified:   false,
			CreatedAt:    now,
			UpdatedAt:    now,
		}
		s.vaults[caseID] = []domain.Vault{vault}
		tc.ChainID = ptr(chainID)
	} else {
		vault = s.vaults[caseID][0]
	}

	nonce, err := GenerateChallengeNonce()
	if err != nil {
		return domain.SignerChallengeResponse{}, err
	}
	expiresAt := now.Add(15 * time.Minute).Truncate(time.Second)

	var labelPtr *string
	if l := strings.TrimSpace(input.HardwareLabel); l != "" {
		labelPtr = &l
	}

	signers := s.signers[caseID]
	foundIdx := -1
	for idx, sg := range signers {
		if sg.SignerRole == input.SignerRole {
			foundIdx = idx
			continue
		}
		if strings.EqualFold(sg.WalletAddress, checksumAddr) {
			return domain.SignerChallengeResponse{}, ErrDuplicateSignerAddress
		}
	}

	var signer domain.VaultSigner
	if foundIdx >= 0 {
		signer = signers[foundIdx]
		if !strings.EqualFold(signer.WalletAddress, checksumAddr) {
			signer.VerifiedAt = nil
			signer.VerificationSignature = nil
		}
		signer.WalletAddress = checksumAddr
		signer.SignerType = signerType
		if labelPtr != nil {
			signer.HardwareLabel = labelPtr
		}
		signers[foundIdx] = signer
	} else {
		signer = domain.VaultSigner{
			ID:            uuid.New(),
			FirmID:        firmID,
			VaultID:       vault.ID,
			SignerRole:    input.SignerRole,
			SignerType:    signerType,
			WalletAddress: checksumAddr,
			HardwareLabel: labelPtr,
			CreatedAt:     now,
		}
		signers = append(signers, signer)
	}
	s.signers[caseID] = signers
	s.signerChallenges[signer.ID] = pendingChallenge{nonce: nonce, expiresAt: expiresAt}

	tc.UpdatedAt = now
	s.cases[caseID] = tc

	msg := ethverify.BuildSignerChallengeMessage(caseID.String(), signer.SignerRole, signer.WalletAddress, nonce, expiresAt)
	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(caseID),
		ActorUserID: ptr(actorUserID),
		Action:      "signer.challenge_issued",
		Metadata:    map[string]any{"signer_role": signer.SignerRole, "wallet_address": signer.WalletAddress},
		CreatedAt:   now,
	})

	return domain.SignerChallengeResponse{
		Signer:           signer,
		ChallengeMessage: msg,
		Nonce:            nonce,
		ExpiresAt:        expiresAt,
	}, nil
}

func (s *MemorySandboxStore) VerifySignerSignature(_ context.Context, firmID, caseID, signerID, actorUserID uuid.UUID, signature string) (domain.VaultSigner, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.VaultSigner{}, ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived || tc.Status == domain.CaseStatusTriggered {
		return domain.VaultSigner{}, ErrCaseLocked
	}
	for _, existingV := range s.vaults[caseID] {
		if existingV.IsVerified {
			return domain.VaultSigner{}, ErrVaultAlreadyDeployed
		}
	}

	signers := s.signers[caseID]
	foundIdx := -1
	for idx, sg := range signers {
		if sg.ID == signerID && sg.FirmID == firmID {
			foundIdx = idx
			break
		}
	}
	if foundIdx < 0 {
		return domain.VaultSigner{}, ErrNotFound
	}

	ch, hasChallenge := s.signerChallenges[signerID]
	if !hasChallenge {
		return domain.VaultSigner{}, ErrChallengeMissing
	}
	now := time.Now().UTC()
	if now.After(ch.expiresAt) {
		delete(s.signerChallenges, signerID)
		return domain.VaultSigner{}, ErrChallengeExpired
	}

	signer := signers[foundIdx]
	msg := ethverify.BuildSignerChallengeMessage(caseID.String(), signer.SignerRole, signer.WalletAddress, ch.nonce, ch.expiresAt)
	if _, err := ethverify.VerifyEIP191(msg, signature, signer.WalletAddress); err != nil {
		return domain.VaultSigner{}, ErrSignatureMismatch
	}

	// Single-use nonce consumed upon successful verification (anti-replay).
	delete(s.signerChallenges, signerID)
	sig := strings.TrimSpace(signature)
	signer.VerificationSignature = &sig
	signer.VerifiedAt = &now
	signers[foundIdx] = signer
	s.signers[caseID] = signers

	verifiedCount := 0
	for _, sg := range signers {
		if sg.VerifiedAt != nil {
			verifiedCount++
		}
	}
	tc.VerifiedSigners = verifiedCount
	if tc.Status == domain.CaseStatusDraft || tc.Status == domain.CaseStatusOnboarding {
		tc.Status = domain.CaseStatusVaultPending
	}
	tc.UpdatedAt = now
	s.cases[caseID] = tc

	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(caseID),
		ActorUserID: ptr(actorUserID),
		Action:      "signer.verified",
		Metadata: map[string]any{
			"signer_role":    signer.SignerRole,
			"wallet_address": signer.WalletAddress,
			"method":         "eip191",
		},
		CreatedAt: now,
	})
	return signer, nil
}

func (s *MemorySandboxStore) FinalizeVaultDeployment(_ context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.DeployVaultInput) (domain.Vault, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.Vault{}, ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived || tc.Status == domain.CaseStatusTriggered {
		return domain.Vault{}, ErrCaseLocked
	}
	if len(s.vaults[caseID]) == 0 {
		return domain.Vault{}, ErrUnverifiedSigners
	}
	if s.vaults[caseID][0].IsVerified {
		return domain.Vault{}, ErrVaultAlreadyDeployed
	}
	checksumVault, err := ethverify.NormalizeAddress(input.VaultAddress)
	if err != nil {
		return domain.Vault{}, ErrInvalidAddress
	}

	signers := s.signers[caseID]
	verifiedCount := 0
	for _, sg := range signers {
		if sg.VerifiedAt != nil {
			verifiedCount++
		}
	}
	if verifiedCount < 3 {
		return domain.Vault{}, ErrUnverifiedSigners
	}

	chainID := input.ChainID
	if chainID == 0 {
		chainID = 84532
	}
	threshold := input.Threshold
	if threshold < 1 {
		threshold = 2
	}
	safeVersion := strings.TrimSpace(input.SafeVersion)
	if safeVersion == "" {
		safeVersion = "1.4.1"
	}

	now := time.Now().UTC()
	v := s.vaults[caseID][0]
	v.ChainID = ptr(chainID)
	v.VaultAddress = checksumVault
	v.SafeVersion = ptr(safeVersion)
	v.DeploymentTxHash = ptr(strings.TrimSpace(input.DeploymentTxHash))
	v.Threshold = threshold
	v.SignerCount = len(signers)
	v.IsVerified = true
	v.UpdatedAt = now
	s.vaults[caseID][0] = v

	tc.VaultAddress = ptr(checksumVault)
	tc.ChainID = ptr(chainID)
	tc.SignerCount = len(signers)
	tc.VerifiedSigners = verifiedCount
	tc.Status = domain.CaseStatusActive
	tc.UpdatedAt = now
	s.cases[caseID] = tc

	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(caseID),
		ActorUserID: ptr(actorUserID),
		Action:      "vault.deployed",
		Metadata: map[string]any{
			"chain_id":           chainID,
			"vault_address":      checksumVault,
			"safe_version":       safeVersion,
			"threshold":          threshold,
			"signer_count":       len(signers),
			"platform_keys_held": 0,
		},
		CreatedAt: now,
	})
	return v, nil
}

func (s *MemorySandboxStore) GetVaultByID(_ context.Context, firmID, caseID, vaultID uuid.UUID) (domain.Vault, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.Vault{}, ErrNotFound
	}
	for _, v := range s.vaults[caseID] {
		if v.ID == vaultID && v.FirmID == firmID {
			return v, nil
		}
	}
	return domain.Vault{}, ErrNotFound
}

func (s *MemorySandboxStore) CreateDocumentRecord(_ context.Context, firmID, caseID, actorUserID uuid.UUID, docType, storagePath, sha256Hash string) (domain.Document, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.Document{}, ErrNotFound
	}
	if tc.Status == domain.CaseStatusArchived {
		return domain.Document{}, ErrCaseLocked
	}

	nextVersion := 1
	for _, existing := range s.documents[caseID] {
		if existing.DocType == docType && existing.Version >= nextVersion {
			nextVersion = existing.Version + 1
		}
	}

	now := time.Now().UTC()
	doc := domain.Document{
		ID:                uuid.New(),
		FirmID:            firmID,
		TrustCaseID:       caseID,
		DocType:           docType,
		StoragePath:       storagePath,
		SHA256Hash:        sha256Hash,
		Version:           nextVersion,
		GeneratedByUserID: ptr(actorUserID),
		GeneratedAt:       now,
	}
	s.documents[caseID] = append(s.documents[caseID], doc)
	sort.Slice(s.documents[caseID], func(i, j int) bool {
		if s.documents[caseID][i].DocType != s.documents[caseID][j].DocType {
			return s.documents[caseID][i].DocType < s.documents[caseID][j].DocType
		}
		return s.documents[caseID][i].Version > s.documents[caseID][j].Version
	})

	tc.UpdatedAt = now
	s.cases[caseID] = tc

	s.auditLogs = append(s.auditLogs, domain.AuditLog{
		ID:          uuid.New(),
		FirmID:      firmID,
		TrustCaseID: ptr(caseID),
		ActorUserID: ptr(actorUserID),
		Action:      "document.generated",
		Metadata: map[string]any{
			"doc_type":    doc.DocType,
			"version":     doc.Version,
			"sha256_hash": doc.SHA256Hash,
		},
		CreatedAt: now,
	})
	return doc, nil
}

func (s *MemorySandboxStore) GetDocumentByID(_ context.Context, firmID, caseID, docID uuid.UUID) (domain.Document, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tc, ok := s.cases[caseID]
	if !ok || tc.FirmID != firmID {
		return domain.Document{}, ErrNotFound
	}
	for _, d := range s.documents[caseID] {
		if d.ID == docID && d.FirmID == firmID {
			return d, nil
		}
	}
	return domain.Document{}, ErrNotFound
}

func (s *MemorySandboxStore) UpdateDocumentHash(_ context.Context, firmID, caseID, docID uuid.UUID, sha256Hash string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	docs := s.documents[caseID]
	for i := range docs {
		if docs[i].ID == docID && docs[i].FirmID == firmID {
			docs[i].SHA256Hash = sha256Hash
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemorySandboxStore) ListAuditLogs(_ context.Context, firmID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	out := make([]domain.AuditLog, 0)
	for _, l := range s.auditLogs {
		if l.FirmID == firmID {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (s *MemorySandboxStore) AppendAuditLog(_ context.Context, entry domain.AuditLog) (domain.AuditLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.ID == uuid.Nil {
		entry.ID = uuid.New()
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}
	if entry.Metadata == nil {
		entry.Metadata = map[string]any{}
	}
	s.auditLogs = append(s.auditLogs, entry)
	return entry, nil
}
