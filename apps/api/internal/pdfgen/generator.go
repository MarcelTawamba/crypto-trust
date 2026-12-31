package pdfgen

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

const (
	DocTypeExhibitA              = "digital_asset_schedule"
	DocTypeLetterOfInstruction   = "letter_of_instruction"
	DocTypeSovereignRecoveryKit  = "sovereign_recovery_kit"
	uplDisclaimerFooter          = "DRAFT SOFTWARE WORKFLOW OUTPUT ONLY -- NOT LEGAL, TAX, OR INVESTMENT ADVICE. REVIEW WITH LICENSED COUNSEL."
)

var ErrUnsupportedDocType = errors.New("unsupported document type")

func IsValidDocType(docType string) bool {
	switch docType {
	case DocTypeExhibitA, DocTypeLetterOfInstruction, DocTypeSovereignRecoveryKit:
		return true
	default:
		return false
	}
}

func FileName(docType string, version int, caseID string) string {
	shortID := caseID
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	return fmt.Sprintf("crypto-trust-%s-%s-v%d.pdf", docType, shortID, version)
}

func Render(docType string, version int, firm domain.Firm, detail domain.TrustCaseDetail) ([]byte, string, error) {
	return renderWithOptions(docType, version, firm, detail, true)
}

func renderWithOptions(docType string, version int, firm domain.Firm, detail domain.TrustCaseDetail, compress bool) ([]byte, string, error) {
	if !IsValidDocType(docType) {
		return nil, "", ErrUnsupportedDocType
	}
	if version < 1 {
		version = 1
	}

	r, g, b := parseHexColor(firm.BrandPrimaryColor)
	pdf := fpdf.New("P", "mm", "Letter", "")
	pdf.SetCompression(compress)
	pdf.SetMargins(15, 16, 15)
	pdf.SetAutoPageBreak(true, 20)

	generatedAt := time.Now().UTC().Format("2006-01-02 15:04:05 UTC")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetDrawColor(226, 232, 240)
		pdf.Line(15, pdf.GetY(), 200.9, pdf.GetY())
		pdf.Ln(2)
		pdf.SetFont("Helvetica", "B", 6.5)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(0, 3.5, uplDisclaimerFooter, "", 1, "C", false, 0, "")
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.CellFormat(
			0,
			3.5,
			fmt.Sprintf("Version v%d  |  Generated %s  |  Page %d of {nb}", version, generatedAt, pdf.PageNo()),
			"",
			0,
			"C",
			false,
			0,
			"",
		)
	})
	pdf.AliasNbPages("{nb}")
	pdf.AddPage()

	title, subtitle := docHeadings(docType)
	drawHeaderBand(pdf, r, g, b, safeASCII(firm.Name), title, subtitle, version)

	var verifiedVault *domain.Vault
	for i := range detail.Vaults {
		if detail.Vaults[i].IsVerified {
			verifiedVault = &detail.Vaults[i]
			break
		}
	}

	if verifiedVault == nil {
		drawBanner(pdf, 255, 251, 235, 146, 64, 14,
			"PROVISIONAL DRAFT: No verified 2-of-3 multi-sig vault has been deployed for this trust case yet. Complete EIP-191 verification and Safe deployment before executing final legal attachments.")
	}

	drawCaseMetaGrid(pdf, detail.TrustCase, firm)

	switch docType {
	case DocTypeExhibitA:
		renderExhibitA(pdf, r, g, b, detail, verifiedVault)
	case DocTypeLetterOfInstruction:
		renderLetterOfInstruction(pdf, r, g, b, detail, verifiedVault)
	case DocTypeSovereignRecoveryKit:
		renderSovereignRecoveryKit(pdf, r, g, b, detail, verifiedVault)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, "", err
	}
	raw := buf.Bytes()
	sum := sha256.Sum256(raw)
	return raw, hex.EncodeToString(sum[:]), nil
}

func docHeadings(docType string) (string, string) {
	switch docType {
	case DocTypeExhibitA:
		return "Exhibit A -- Digital Asset Schedule", "Non-Custodial Vault Metadata & External Digital Asset Inventory"
	case DocTypeLetterOfInstruction:
		return "Confidential Letter of Instruction", "Plain-English Successor Trustee Recovery Playbook"
	case DocTypeSovereignRecoveryKit:
		return "Sovereign Recovery Kit (Zero Lock-In)", "Platform-Independent Emergency Recovery via app.safe.global"
	default:
		return "Digital Asset Document", "Crypto Trust B2B2C Workflow"
	}
}

func drawHeaderBand(pdf *fpdf.Fpdf, r, g, b int, firmName, title, subtitle string, version int) {
	pdf.SetFillColor(r, g, b)
	pdf.Rect(15, 12, 185.9, 25, "F")
	pdf.SetXY(20, 15.5)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.CellFormat(140, 4.5, strings.ToUpper(firmName), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(35.9, 4.5, fmt.Sprintf("VERSION v%d", version), "", 1, "R", false, 0, "")

	pdf.SetX(20)
	pdf.SetFont("Helvetica", "B", 15)
	pdf.CellFormat(175.9, 7.5, safeASCII(title), "", 1, "L", false, 0, "")

	pdf.SetX(20)
	pdf.SetFont("Helvetica", "", 8.8)
	pdf.CellFormat(175.9, 5, safeASCII(subtitle), "", 1, "L", false, 0, "")
	pdf.SetY(42)
}

func drawBanner(pdf *fpdf.Fpdf, bgR, bgG, bgB, fgR, fgG, fgB int, text string) {
	pdf.SetFillColor(bgR, bgG, bgB)
	pdf.SetDrawColor(fgR, fgG, fgB)
	pdf.SetTextColor(fgR, fgG, fgB)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.MultiCell(185.9, 4.5, safeASCII(text), "1", "L", true)
	pdf.Ln(3)
}

func drawSectionHeading(pdf *fpdf.Fpdf, r, g, b int, title string) {
	pdf.Ln(2)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.CellFormat(0, 6, safeASCII(title), "", 1, "L", false, 0, "")
	pdf.SetDrawColor(r, g, b)
	pdf.SetLineWidth(0.5)
	pdf.Line(15, pdf.GetY(), 200.9, pdf.GetY())
	pdf.SetLineWidth(0.2)
	pdf.Ln(3)
}

func drawCaseMetaGrid(pdf *fpdf.Fpdf, tc domain.TrustCase, firm domain.Firm) {
	pdf.SetFillColor(248, 250, 252)
	pdf.SetDrawColor(226, 232, 240)
	startY := pdf.GetY()
	pdf.Rect(15, startY, 185.9, 24, "DF")

	pdf.SetXY(18, startY+2.5)
	metaCell(pdf, 90, "TRUST NAME", safeASCII(tc.TrustName))
	metaCell(pdf, 45, "GOVERNING STATE", safeASCII(tc.GoverningState))
	metaCell(pdf, 44, "CASE STATUS", strings.ToUpper(strings.ReplaceAll(tc.Status, "_", " ")))

	pdf.SetXY(18, startY+13)
	metaCell(pdf, 90, "TRUST CASE ID", tc.ID.String())
	metaCell(pdf, 45, "KEY TOPOLOGY", topologyLabel(tc.KeyTopology))
	metaCell(pdf, 44, "ISSUING FIRM", safeASCII(firm.Name))
	pdf.SetY(startY + 27)
}

func metaCell(pdf *fpdf.Fpdf, w float64, label, value string) {
	x, y := pdf.GetXY()
	pdf.SetFont("Helvetica", "B", 6.5)
	pdf.SetTextColor(100, 116, 139)
	pdf.CellFormat(w, 3.5, label, "", 2, "L", false, 0, "")
	pdf.SetFont("Helvetica", "B", 8.2)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(w, 4.5, truncate(value, int(w/1.75)), "", 0, "L", false, 0, "")
	pdf.SetXY(x+w, y)
}

func renderExhibitA(pdf *fpdf.Fpdf, r, g, b int, detail domain.TrustCaseDetail, verifiedVault *domain.Vault) {
	drawSectionHeading(pdf, r, g, b, "1. Non-Custodial Multi-Sig Vault Metadata")
	if verifiedVault != nil {
		keyValRow(pdf, "Network / Chain ID", fmt.Sprintf("%s (Chain ID %d)", chainName(verifiedVault.ChainID), derefInt(verifiedVault.ChainID)))
		keyValRow(pdf, "Safe Contract Address", verifiedVault.VaultAddress)
		keyValRow(pdf, "Safe Version", derefStr(verifiedVault.SafeVersion, "1.4.1"))
		keyValRow(pdf, "Signing Threshold", fmt.Sprintf("%d-of-%d", verifiedVault.Threshold, verifiedVault.SignerCount))
		keyValRow(pdf, "Deployment Tx Hash", derefStr(verifiedVault.DeploymentTxHash, "Not recorded"))
	} else if len(detail.Vaults) > 0 {
		v := detail.Vaults[0]
		keyValRow(pdf, "Vault Status", "Pending deployment / awaiting 3-of-3 EIP-191 proofs")
		keyValRow(pdf, "Target Network", fmt.Sprintf("%s (Chain ID %d)", chainName(v.ChainID), derefInt(v.ChainID)))
		keyValRow(pdf, "Target Threshold", fmt.Sprintf("%d-of-%d", v.Threshold, v.SignerCount))
	} else {
		pdf.SetFont("Helvetica", "I", 8.5)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(0, 6, "No multi-sig vault configured yet for this trust case.", "", 1, "L", false, 0, "")
	}

	drawSectionHeading(pdf, r, g, b, "2. Authorized Signers (Public Keys Only -- Zero Private Keys Stored)")
	drawSignersTable(pdf, detail.Signers)

	drawSectionHeading(pdf, r, g, b, "3. Non-Vault Digital Asset Inventory (External Accounts & Legacy Wallets)")
	drawAssetsTable(pdf, detail.AssetInventory)

	drawSectionHeading(pdf, r, g, b, "4. Zero-Custody & Non-Fiduciary Attestation")
	drawBanner(pdf, 236, 253, 245, 6, 95, 70,
		"ZERO-CUSTODY ATTESTATION: Law Firm Keys Held = 0  |  Crypto Trust Platform Keys Held = 0. "+
			"This schedule records public blockchain identifiers and server-blind metadata only. No seed phrases, "+
			"private keys, extended private keys (xprv), exchange passwords, or plaintext physical locations are stored.")
}

func renderLetterOfInstruction(pdf *fpdf.Fpdf, r, g, b int, detail domain.TrustCaseDetail, verifiedVault *domain.Vault) {
	drawSectionHeading(pdf, r, g, b, "1. Purpose & How This Vault Works (Plain English)")
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(51, 65, 85)
	pdf.MultiCell(185.9, 4.8,
		"This Confidential Letter of Instruction guides the Successor Trustee step by step if the Grantor passes away "+
			"or becomes legally incapacitated. Unlike a bank account, a blockchain ignores paper trust documents. This trust "+
			"uses a non-custodial 2-of-3 Safe smart-account vault: any 2 of the 3 authorized hardware wallets are required "+
			"to move funds.", "", "L", false)
	pdf.Ln(2)
	pdf.MultiCell(185.9, 4.8,
		"Under the default Grantor-Majority 2-of-3 structure, Key 1 (daily wallet) and Key 2 (estate backup stored in a "+
			"bank safe deposit box or estate vault) belong to the Grantor, while Key 3 belongs to the Successor Trustee. "+
			"Neither the law firm nor Crypto Trust holds any signing key.", "", "L", false)

	drawSectionHeading(pdf, r, g, b, "2. Step-by-Step Recovery Checklist for the Successor Trustee")
	steps := []string{
		"1. Gather certified copies of the death certificate (or incapacity order) and the executed Trust Agreement with Exhibit A.",
		"2. Contact the estate attorney listed above to confirm your appointment as Successor Trustee.",
		"3. Present the legal documents to the institution holding Key 2 (Grantor Estate Backup) to lawfully retrieve the backup hardware wallet.",
		"4. Locate your own Key 3 (Successor Trustee hardware wallet) and the offline Case Recovery Passphrase stored in the physical trust binder.",
		"5. Review the external exchange accounts listed below and initiate standard estate transfer requests where applicable.",
		"6. Use the companion Sovereign Recovery Kit PDF to recover Safe assets directly via https://app.safe.global using Key 2 + Key 3.",
		"7. NEVER enter a 12-word or 24-word seed phrase into any website, email, or support chat. Legitimate recovery uses hardware wallets directly.",
	}
	pdf.SetFont("Helvetica", "", 8.8)
	pdf.SetTextColor(30, 41, 59)
	for _, st := range steps {
		pdf.MultiCell(185.9, 4.8, st, "", "L", false)
		pdf.Ln(1)
	}

	drawSectionHeading(pdf, r, g, b, "3. Offline Case Recovery Passphrase (DO NOT UPLOAD)")
	pdf.SetFillColor(248, 250, 252)
	pdf.SetDrawColor(148, 163, 184)
	y := pdf.GetY()
	pdf.Rect(15, y, 185.9, 26, "DF")
	pdf.SetXY(19, y+3)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(178, 4.5, "Physical storage location hints are encrypted client-side with AES-256-GCM (PBKDF2-SHA256 600k iterations).", "", 1, "L", false, 0, "")
	pdf.SetX(19)
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(71, 85, 105)
	pdf.CellFormat(178, 4.5, "Write the offline Case Recovery Passphrase ONLY on the printed binder copy below:", "", 1, "L", false, 0, "")
	pdf.SetX(19)
	pdf.Ln(4)
	pdf.SetDrawColor(100, 116, 139)
	pdf.Line(19, pdf.GetY(), 196, pdf.GetY())
	pdf.Ln(5)
	pdf.Line(19, pdf.GetY(), 196, pdf.GetY())
	pdf.SetY(y + 30)

	drawSectionHeading(pdf, r, g, b, "4. Quick Reference -- Vault & Non-Vault Holdings")
	if verifiedVault != nil {
		keyValRow(pdf, "Safe Vault Address", fmt.Sprintf("%s (%s)", verifiedVault.VaultAddress, chainName(verifiedVault.ChainID)))
	}
	drawAssetsTable(pdf, detail.AssetInventory)
}

func renderSovereignRecoveryKit(pdf *fpdf.Fpdf, r, g, b int, detail domain.TrustCaseDetail, verifiedVault *domain.Vault) {
	drawBanner(pdf, 236, 253, 245, 6, 95, 70,
		"ZERO VENDOR LOCK-IN GUARANTEE: Estate plans span 10 to 30+ years. Because this vault is a standard Safe "+
			"smart account on a public blockchain, funds remain 100% recoverable even if Crypto Trust ceases to exist.")

	drawSectionHeading(pdf, r, g, b, "1. On-Chain Safe Recovery Parameters")
	if verifiedVault != nil {
		keyValRow(pdf, "Network", chainName(verifiedVault.ChainID))
		keyValRow(pdf, "Chain ID", strconv.Itoa(derefInt(verifiedVault.ChainID)))
		keyValRow(pdf, "Safe Contract Address", verifiedVault.VaultAddress)
		keyValRow(pdf, "Safe Version", derefStr(verifiedVault.SafeVersion, "1.4.1"))
		keyValRow(pdf, "Required Threshold", fmt.Sprintf("%d of %d owner signatures", verifiedVault.Threshold, verifiedVault.SignerCount))
		keyValRow(pdf, "Deployment Tx Hash", derefStr(verifiedVault.DeploymentTxHash, "Not recorded"))
	} else {
		keyValRow(pdf, "Status", "Draft -- complete vault deployment before archiving final recovery kit")
	}

	drawSectionHeading(pdf, r, g, b, "2. Authorized Owner Addresses & Hardware Devices")
	drawSignersTable(pdf, detail.Signers)

	drawSectionHeading(pdf, r, g, b, "3. Platform-Independent Recovery via app.safe.global")
	steps := []string{
		"Step 1: Open a trusted desktop browser and navigate directly to https://app.safe.global (verify exact spelling and HTTPS padlock).",
		"Step 2: Connect Key 2 (Grantor Estate Backup) or Key 3 (Successor Trustee) using your hardware wallet (Ledger / Trezor / WalletConnect).",
		"Step 3: Choose 'Add existing account' (Load Safe), select the network and Chain ID listed in Section 1, and paste the Safe Contract Address exactly.",
		"Step 4: Confirm the Safe owners and threshold displayed on screen match Section 2 above before proposing any transaction.",
		"Step 5: Click 'New Transaction' -> 'Send tokens', enter the estate distribution destination address, and confirm with Hardware Wallet #1 (1 of 2 signatures).",
		"Step 6: Connect the second authorized hardware wallet, review the exact destination and amount on the hardware screen, and approve the second signature (2 of 2) to execute on-chain.",
	}
	pdf.SetFont("Helvetica", "", 8.8)
	pdf.SetTextColor(30, 41, 59)
	for _, st := range steps {
		pdf.MultiCell(185.9, 4.8, st, "", "L", false)
		pdf.Ln(1.2)
	}

	drawSectionHeading(pdf, r, g, b, "4. Document Integrity Verification (SHA-256)")
	pdf.SetFont("Helvetica", "", 8.3)
	pdf.SetTextColor(71, 85, 105)
	pdf.MultiCell(185.9, 4.4,
		"Compare the SHA-256 fingerprint stored inside the Crypto Trust Audit Trail against this PDF file locally "+
			"at any time using macOS/Linux Terminal:", "", "L", false)
	pdf.Ln(1.5)
	pdf.SetFillColor(15, 23, 42)
	pdf.SetTextColor(153, 246, 228)
	pdf.SetFont("Courier", "", 8)
	pdf.CellFormat(185.9, 7, "  shasum -a 256 <downloaded-recovery-kit.pdf>", "", 1, "L", true, 0, "")
}

func drawSignersTable(pdf *fpdf.Fpdf, signers []domain.VaultSigner) {
	if len(signers) == 0 {
		pdf.SetFont("Helvetica", "I", 8.5)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(0, 6, "No signers registered yet.", "", 1, "L", false, 0, "")
		return
	}

	pdf.SetFillColor(241, 245, 249)
	pdf.SetDrawColor(203, 213, 225)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Helvetica", "B", 7.2)
	pdf.CellFormat(34, 6, "SIGNER ROLE", "1", 0, "L", true, 0, "")
	pdf.CellFormat(38, 6, "HARDWARE LABEL", "1", 0, "L", true, 0, "")
	pdf.CellFormat(62, 6, "PUBLIC WALLET ADDRESS", "1", 0, "L", true, 0, "")
	pdf.CellFormat(24, 6, "EIP-191 PROOF", "1", 0, "L", true, 0, "")
	pdf.CellFormat(27.9, 6, "LOCATION HINT", "1", 1, "L", true, 0, "")

	pdf.SetFont("Helvetica", "", 7)
	pdf.SetTextColor(51, 65, 85)
	for _, sg := range signers {
		verified := "Pending"
		if sg.VerifiedAt != nil {
			verified = sg.VerifiedAt.UTC().Format("2006-01-02")
		}
		hintStatus := "Not set"
		if sg.EncryptedLocationHint != nil {
			hintStatus = "AES-256-GCM"
		}
		pdf.CellFormat(34, 6, truncate(safeASCII(sg.SignerRole), 21), "1", 0, "L", false, 0, "")
		pdf.CellFormat(38, 6, truncate(safeASCII(derefStr(sg.HardwareLabel, sg.SignerType)), 24), "1", 0, "L", false, 0, "")
		pdf.SetFont("Courier", "", 6.2)
		pdf.CellFormat(62, 6, sg.WalletAddress, "1", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 7)
		pdf.CellFormat(24, 6, verified, "1", 0, "L", false, 0, "")
		pdf.CellFormat(27.9, 6, hintStatus, "1", 1, "L", false, 0, "")
	}
	pdf.Ln(2)
}

func drawAssetsTable(pdf *fpdf.Fpdf, assets []domain.AssetInventoryItem) {
	if len(assets) == 0 {
		pdf.SetFont("Helvetica", "I", 8.5)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(0, 6, "No external exchange accounts or legacy wallets recorded.", "", 1, "L", false, 0, "")
		return
	}

	pdf.SetFillColor(241, 245, 249)
	pdf.SetDrawColor(203, 213, 225)
	pdf.SetTextColor(15, 23, 42)
	pdf.SetFont("Helvetica", "B", 7.2)
	pdf.CellFormat(34, 6, "CATEGORY", "1", 0, "L", true, 0, "")
	pdf.CellFormat(48, 6, "INSTITUTION / LABEL", "1", 0, "L", true, 0, "")
	pdf.CellFormat(44, 6, "PUBLIC IDENTIFIER", "1", 0, "L", true, 0, "")
	pdf.CellFormat(32, 6, "NETWORK", "1", 0, "L", true, 0, "")
	pdf.CellFormat(27.9, 6, "NOTES", "1", 1, "L", true, 0, "")

	pdf.SetFont("Helvetica", "", 7)
	pdf.SetTextColor(51, 65, 85)
	for _, a := range assets {
		notes := "None"
		if a.EncryptedNotes != nil {
			notes = "Encrypted"
		}
		pdf.CellFormat(34, 6, truncate(strings.ReplaceAll(a.AssetCategory, "_", " "), 20), "1", 0, "L", false, 0, "")
		pdf.CellFormat(48, 6, truncate(safeASCII(a.InstitutionOrLabel), 29), "1", 0, "L", false, 0, "")
		pdf.SetFont("Courier", "", 6.2)
		pdf.CellFormat(44, 6, truncate(safeASCII(derefStr(a.PublicIdentifier, "--")), 28), "1", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 7)
		pdf.CellFormat(32, 6, truncate(safeASCII(derefStr(a.NetworkHint, "--")), 19), "1", 0, "L", false, 0, "")
		pdf.CellFormat(27.9, 6, notes, "1", 1, "L", false, 0, "")
	}
	pdf.Ln(2)
}

func keyValRow(pdf *fpdf.Fpdf, key, val string) {
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetTextColor(100, 116, 139)
	pdf.CellFormat(46, 5, safeASCII(key)+":", "", 0, "L", false, 0, "")
	pdf.SetFont("Courier", "", 7.5)
	pdf.SetTextColor(15, 23, 42)
	pdf.CellFormat(139.9, 5, safeASCII(val), "", 1, "L", false, 0, "")
}

func parseHexColor(hexStr string) (int, int, int) {
	s := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(s) != 6 {
		return 15, 118, 110
	}
	r, err1 := strconv.ParseInt(s[0:2], 16, 32)
	g, err2 := strconv.ParseInt(s[2:4], 16, 32)
	b, err3 := strconv.ParseInt(s[4:6], 16, 32)
	if err1 != nil || err2 != nil || err3 != nil {
		return 15, 118, 110
	}
	return int(r), int(g), int(b)
}

func safeASCII(s string) string {
	replacer := strings.NewReplacer(
		"\u2014", "--",
		"\u2013", "-",
		"\u2022", "*",
		"\u2192", "->",
		"\u2265", ">=",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", `"`,
		"\u201d", `"`,
		"\u2026", "...",
	)
	out := replacer.Replace(s)
	var b strings.Builder
	b.Grow(len(out))
	for _, r := range out {
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		} else if r == '\n' || r == '\t' {
			b.WriteRune(' ')
		} else {
			b.WriteRune('*')
		}
	}
	return b.String()
}

func truncate(s string, max int) string {
	if max <= 3 || len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func derefStr(p *string, fallback string) string {
	if p == nil || strings.TrimSpace(*p) == "" {
		return fallback
	}
	return *p
}

func derefInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func chainName(chainID *int) string {
	if chainID == nil {
		return "Bitcoin"
	}
	switch *chainID {
	case 1:
		return "Ethereum Mainnet"
	case 8453:
		return "Base Mainnet"
	case 84532:
		return "Base Sepolia Testnet"
	case 42161:
		return "Arbitrum One"
	default:
		return fmt.Sprintf("EVM Chain %d", *chainID)
	}
}

func topologyLabel(t string) string {
	switch t {
	case domain.TopologyGrantorMajority:
		return "Grantor-Majority 2-of-3"
	case domain.TopologyCollaborativeAdvisor:
		return "Collaborative Advisor 2-of-3"
	case domain.TopologyTimelockedRecovery:
		return "Timelocked Recovery"
	default:
		return t
	}
}
