package pdfgen

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

func sampleFirmAndDetail(withVerifiedVault bool) (domain.Firm, domain.TrustCaseDetail) {
	now := time.Now().UTC()
	firm := domain.Firm{
		ID:                uuid.New(),
		Name:              "Apex Estate Counsel LLP",
		Slug:              "apex-estate-counsel",
		BrandPrimaryColor: "#0F766E",
	}
	chainID := 84532
	safeVer := "1.4.1"
	txHash := "0x8b4c5e9f1a2d3c4b5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6b7c8d"
	label := "Ledger Flex — Daily"
	pubID := "acct_••••_8492"
	net := "Ethereum"

	detail := domain.TrustCaseDetail{
		TrustCase: domain.TrustCase{
			ID:             uuid.New(),
			FirmID:         firm.ID,
			TrustName:      "The Vance Family Revocable Trust",
			GoverningState: "TX",
			KeyTopology:    domain.TopologyGrantorMajority,
			Status:         domain.CaseStatusActive,
		},
		Signers: []domain.VaultSigner{
			{
				ID:            uuid.New(),
				SignerRole:    "grantor_primary",
				SignerType:    "hardware_wallet",
				WalletAddress: "0xA1B2c3D4e5F60718293A4b5C6d7E8f9012345678",
				HardwareLabel: &label,
				VerifiedAt:    &now,
				EncryptedLocationHint: &domain.EncryptedEnvelope{
					Version: 1, Alg: "AES-256-GCM", KDF: "PBKDF2-SHA256", Iterations: 600000,
				},
			},
		},
		AssetInventory: []domain.AssetInventoryItem{
			{
				ID:                 uuid.New(),
				AssetCategory:      "exchange_account",
				InstitutionOrLabel: "Coinbase Prime",
				PublicIdentifier:   &pubID,
				NetworkHint:        &net,
			},
		},
	}

	if withVerifiedVault {
		detail.Vaults = []domain.Vault{
			{
				ID:               uuid.New(),
				ChainFamily:      "evm",
				ChainID:          &chainID,
				VaultAddress:     "0x71C7656EC7ab88b098defB751B7401B5f6d8976F",
				SafeVersion:      &safeVer,
				DeploymentTxHash: &txHash,
				Threshold:        2,
				SignerCount:      3,
				IsVerified:       true,
			},
		}
	}
	return firm, detail
}

func TestRenderAllDocTypes(t *testing.T) {
	firm, detail := sampleFirmAndDetail(true)
	types := []string{DocTypeExhibitA, DocTypeLetterOfInstruction, DocTypeSovereignRecoveryKit}

	for _, dt := range types {
		t.Run(dt, func(t *testing.T) {
			data, hash, err := renderWithOptions(dt, 1, firm, detail, false)
			if err != nil {
				t.Fatalf("render error: %v", err)
			}
			if !bytes.HasPrefix(data, []byte("%PDF-")) {
				t.Fatal("missing %PDF- header")
			}
			if !bytes.Contains(data, []byte("%%EOF")) {
				t.Fatal("missing PDF EOF trailer")
			}
			sum := sha256.Sum256(data)
			if hash != hex.EncodeToString(sum[:]) {
				t.Fatalf("sha256 mismatch: got %s want %s", hash, hex.EncodeToString(sum[:]))
			}
			if !bytes.Contains(data, []byte("NOT LEGAL, TAX, OR INVESTMENT ADVICE")) {
				t.Fatal("missing UPL disclaimer footer")
			}
			if dt == DocTypeSovereignRecoveryKit && !bytes.Contains(data, []byte("app.safe.global")) {
				t.Fatal("recovery kit missing app.safe.global reference")
			}
		})
	}
}

func TestProvisionalDraftBannerWhenVaultUnverified(t *testing.T) {
	firm, detail := sampleFirmAndDetail(false)
	data, _, err := renderWithOptions(DocTypeExhibitA, 1, firm, detail, false)
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if !bytes.Contains(data, []byte("PROVISIONAL DRAFT")) {
		t.Fatal("expected PROVISIONAL DRAFT banner when no verified vault exists")
	}
}

func TestRejectsUnsupportedDocType(t *testing.T) {
	firm, detail := sampleFirmAndDetail(true)
	if _, _, err := Render("invalid_doc", 1, firm, detail); err == nil {
		t.Fatal("expected error for unsupported doc type")
	}
}
