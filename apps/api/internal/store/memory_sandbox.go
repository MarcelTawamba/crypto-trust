package store

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

type MemorySandboxStore struct {
	mu             sync.RWMutex
	firms          map[uuid.UUID]domain.Firm
	cases          map[uuid.UUID]domain.TrustCase
	vaults         map[uuid.UUID][]domain.Vault
	signers        map[uuid.UUID][]domain.VaultSigner
	assetInventory map[uuid.UUID][]domain.AssetInventoryItem
	documents      map[uuid.UUID][]domain.Document
	checkIns       map[uuid.UUID][]domain.CheckIn
	auditLogs      []domain.AuditLog
}

func ptr[T any](v T) *T { return &v }

func NewMemorySandboxStore() *MemorySandboxStore {
	s := &MemorySandboxStore{
		firms:          make(map[uuid.UUID]domain.Firm),
		cases:          make(map[uuid.UUID]domain.TrustCase),
		vaults:         make(map[uuid.UUID][]domain.Vault),
		signers:        make(map[uuid.UUID][]domain.VaultSigner),
		assetInventory: make(map[uuid.UUID][]domain.AssetInventoryItem),
		documents:      make(map[uuid.UUID][]domain.Document),
		checkIns:       make(map[uuid.UUID][]domain.CheckIn),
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
				Salt:       "kP9mR2xL7qN4vB8c",
				IV:         "dT5wY1zH3jF6",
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
				Salt:       "mN4bV7cX2zL9qP1w",
				IV:         "rK8jH5gF3dS6",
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
				Salt:       "qW3eR5tY7uI9oP1a",
				IV:         "zX2cV4bN6mK8",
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
				Salt:       "aS1dF2gH3jK4lP5o",
				IV:         "pO9iU8yT7rE6",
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

	// Case 2: Vault Pending (Apex)
	okonkwoCaseID := uuid.MustParse("cccc1111-1111-4111-8111-000000000002")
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
		ClientEmail:     ptr("chidi.okonkwo@example.com"),
		CreatedAt:       now.AddDate(0, -1, -5),
		UpdatedAt:       now.AddDate(0, 0, -5),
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
		VerifiedSigners: 1,
		ClientEmail:     ptr("mei.chen@example.com"),
		CreatedAt:       now.AddDate(0, 0, -12),
		UpdatedAt:       now.AddDate(0, 0, -1),
	}

	// Case 4: Separate Tenant — Harbor Trust & Fiduciary (Wyoming)
	// Used to verify strict cross-tenant isolation.
	mercerCaseID := uuid.MustParse("cccc2222-2222-4222-8222-000000000001")
	s.cases[mercerCaseID] = domain.TrustCase{
		ID:              mercerCaseID,
		FirmID:          harborID,
		TrustName:       "The Mercer Dynasty Trust",
		GoverningState:  "WY",
		KeyTopology:     domain.TopologyGrantorMajority,
		Status:          domain.CaseStatusActive,
		SignerCount:     3,
		VerifiedSigners: 3,
		VaultAddress:    ptr("0x99F14A22b18d7E031A9d6B5C4E3F2a1B0c9D8E7F"),
		ChainID:         ptr(8453),
		ClientEmail:     ptr("arthur.mercer@example.com"),
		NextCheckInAt:   ptr(now.AddDate(0, 6, 4)),
		CreatedAt:       now.AddDate(0, -1, -20),
		UpdatedAt:       now.AddDate(0, 0, -2),
	}

	// Seed audit logs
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

	return domain.TrustCaseDetail{
		TrustCase:      tc,
		Vaults:         nonNil(s.vaults[caseID]),
		Signers:        nonNil(s.signers[caseID]),
		AssetInventory: nonNil(s.assetInventory[caseID]),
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
