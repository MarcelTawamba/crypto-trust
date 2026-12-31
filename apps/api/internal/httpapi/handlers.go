package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/auth"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/billing"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/docstore"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/ethrpc"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/pdfgen"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/store"
)

type Handlers struct {
	store         store.Store
	blobStore     docstore.BlobStore
	balanceReader *ethrpc.BalanceReader
	billing       *billing.Service
	logger        *slog.Logger
	sandboxMode   bool
}

var (
	validSignerRoles = map[string]bool{
		"grantor_primary":   true,
		"grantor_backup":    true,
		"successor_trustee": true,
		"backup_advisor":    true,
	}
	validSignerTypes = map[string]bool{
		"hardware_wallet": true,
		"passkey":         true,
		"eoa":             true,
	}
	validTopologies = map[string]bool{
		domain.TopologyGrantorMajority:      true,
		domain.TopologyCollaborativeAdvisor: true,
		domain.TopologyTimelockedRecovery:   true,
	}
	validInviteRoles = map[string]bool{
		domain.RoleClient:    true,
		domain.RoleSuccessor: true,
		domain.RoleAdvisor:   true,
	}
	validAssetCategories = map[string]bool{
		"exchange_account": true,
		"hardware_wallet":  true,
		"software_wallet":  true,
		"other":            true,
	}
)

func (h *Handlers) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":                 "ok",
		"mode":                   h.store.Mode(),
		"sandbox_auth":           h.sandboxMode,
		"zero_custody_guardrail": "active",
		"platform_keys_held":     0,
	})
}

func (h *Handlers) ListFirms(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	if !h.sandboxMode {
		firm, err := h.store.GetFirmByID(r.Context(), p.FirmID)
		if err != nil {
			h.handleStoreErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"firms": []domain.Firm{firm}})
		return
	}

	firms, err := h.store.ListFirms(r.Context())
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"firms": firms})
}

func (h *Handlers) GetCurrentFirm(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	firm, err := h.store.GetFirmByID(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, firm)
}

func (h *Handlers) ListTrustCases(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	cases, err := h.store.ListTrustCases(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"trust_cases": cases})
}

func (h *Handlers) GetTrustCase(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	detail, err := h.store.GetTrustCaseDetail(r.Context(), p.FirmID, caseID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (h *Handlers) CreateTrustCase(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}

	var input domain.CreateTrustCaseInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}

	input.TrustName = strings.TrimSpace(input.TrustName)
	input.GoverningState = strings.ToUpper(strings.TrimSpace(input.GoverningState))
	if len(input.TrustName) < 3 || len(input.TrustName) > 160 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "trust_name must be between 3 and 160 characters")
		return
	}
	if len(input.GoverningState) != 2 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "governing_state must be a 2-letter US state code")
		return
	}
	if input.KeyTopology == "" {
		input.KeyTopology = domain.TopologyGrantorMajority
	}
	if !validTopologies[input.KeyTopology] {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "unsupported key_topology")
		return
	}

	created, err := h.store.CreateTrustCase(r.Context(), p.FirmID, p.UserID, input)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handlers) UpdateTrustCaseStatus(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}

	var input domain.UpdateTrustCaseStatusInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	input.Status = strings.TrimSpace(input.Status)
	if input.Status == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "status is required")
		return
	}

	updated, err := h.store.UpdateTrustCaseStatus(r.Context(), p.FirmID, caseID, p.UserID, input.Status)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handlers) CreateInvitation(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}

	var input domain.CreateInvitationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	input.Email = strings.TrimSpace(input.Email)
	input.Role = strings.TrimSpace(input.Role)
	if !strings.Contains(input.Email, "@") || len(input.Email) < 5 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "valid email is required")
		return
	}
	if !validInviteRoles[input.Role] {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "role must be client, successor, or advisor")
		return
	}

	inv, rawToken, err := h.store.CreateInvitation(r.Context(), p.FirmID, caseID, p.UserID, input)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, domain.CreateInvitationResponse{
		Invitation:  inv,
		InviteToken: rawToken,
		InviteURL:   "/invite/" + rawToken,
	})
}

func (h *Handlers) GetInvitationPreview(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(chi.URLParam(r, "token"))
	if token == "" {
		writeError(w, http.StatusBadRequest, "invalid_token", "invitation token is required")
		return
	}
	preview, err := h.store.GetInvitationPreviewByToken(r.Context(), token)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, preview)
}

func (h *Handlers) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimSpace(chi.URLParam(r, "token"))
	if token == "" {
		writeError(w, http.StatusBadRequest, "invalid_token", "invitation token is required")
		return
	}

	var input domain.AcceptInvitationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	input.FullName = strings.TrimSpace(input.FullName)
	if len(input.FullName) < 2 || len(input.FullName) > 120 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "full_name must be between 2 and 120 characters")
		return
	}

	resp, err := h.store.AcceptInvitation(r.Context(), token, input.FullName)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) AddAssetInventory(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}

	var input domain.CreateAssetInventoryInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	if !validAssetCategories[input.AssetCategory] {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "invalid asset_category")
		return
	}
	input.InstitutionOrLabel = strings.TrimSpace(input.InstitutionOrLabel)
	if len(input.InstitutionOrLabel) < 2 || len(input.InstitutionOrLabel) > 160 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "institution_or_label must be between 2 and 160 characters")
		return
	}
	if input.EncryptedNotes != nil {
		if err := domain.ValidateEncryptedEnvelope(input.EncryptedNotes); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "invalid_encrypted_envelope", err.Error())
			return
		}
	}

	item, err := h.store.AddAssetInventory(r.Context(), p.FirmID, caseID, p.UserID, input)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *Handlers) DeleteAssetInventory(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	assetID, err := uuid.Parse(chi.URLParam(r, "assetId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "asset id must be a valid UUID")
		return
	}
	if err := h.store.DeleteAssetInventory(r.Context(), p.FirmID, caseID, assetID, p.UserID); err != nil {
		h.handleStoreErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) UpdateSignerEncryptedHint(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	signerID, err := uuid.Parse(chi.URLParam(r, "signerId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "signer id must be a valid UUID")
		return
	}

	var input domain.UpdateSignerEncryptedHintInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	if err := domain.ValidateEncryptedEnvelope(input.EncryptedLocationHint); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_encrypted_envelope", err.Error())
		return
	}

	updated, err := h.store.UpdateSignerEncryptedHint(r.Context(), p.FirmID, caseID, signerID, p.UserID, input)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (h *Handlers) GenerateDocument(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}

	var input domain.GenerateDocumentInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	docType := strings.TrimSpace(input.DocType)
	if !pdfgen.IsValidDocType(docType) {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "doc_type must be digital_asset_schedule, letter_of_instruction, or sovereign_recovery_kit")
		return
	}

	firm, err := h.store.GetFirmByID(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	detail, err := h.store.GetTrustCaseDetail(r.Context(), p.FirmID, caseID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	if detail.TrustCase.Status == domain.CaseStatusArchived {
		h.handleStoreErr(w, store.ErrCaseLocked)
		return
	}

	nextVersion := 1
	for _, d := range detail.Documents {
		if d.DocType == docType && d.Version >= nextVersion {
			nextVersion = d.Version + 1
		}
	}

	pdfBytes, shaHex, err := pdfgen.Render(docType, nextVersion, firm, detail)
	if err != nil {
		h.logger.Error("pdf_render_error", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "pdf_render_error", "failed to render PDF document")
		return
	}

	storageKey := fmt.Sprintf("firms/%s/cases/%s/%s-v%d-%s.pdf", p.FirmID.String(), caseID.String(), docType, nextVersion, shaHex[:12])
	if err := h.blobStore.Put(r.Context(), storageKey, pdfBytes); err != nil {
		h.logger.Error("blob_store_put_error", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "storage_error", "failed to store generated PDF")
		return
	}

	doc, err := h.store.CreateDocumentRecord(r.Context(), p.FirmID, caseID, p.UserID, docType, storageKey, shaHex)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, doc)
}

func (h *Handlers) DownloadDocument(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	docID, err := uuid.Parse(chi.URLParam(r, "docId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "document id must be a valid UUID")
		return
	}

	doc, err := h.store.GetDocumentByID(r.Context(), p.FirmID, caseID, docID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}

	data, err := h.blobStore.Get(r.Context(), doc.StoragePath)
	if err != nil {
		if errors.Is(err, docstore.ErrNotFound) {
			writeError(w, http.StatusNotFound, "blob_not_found", "document artifact not found in storage")
			return
		}
		h.logger.Error("blob_store_get_error", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "storage_error", "failed to load PDF artifact")
		return
	}

	fileName := pdfgen.FileName(doc.DocType, doc.Version, caseID.String())
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="`+fileName+`"`)
	w.Header().Set("X-Document-SHA256", doc.SHA256Hash)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func (h *Handlers) VerifyDocument(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	docID, err := uuid.Parse(chi.URLParam(r, "docId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "document id must be a valid UUID")
		return
	}

	doc, err := h.store.GetDocumentByID(r.Context(), p.FirmID, caseID, docID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	data, err := h.blobStore.Get(r.Context(), doc.StoragePath)
	if err != nil {
		if errors.Is(err, docstore.ErrNotFound) {
			writeError(w, http.StatusNotFound, "blob_not_found", "document artifact not found in storage")
			return
		}
		h.logger.Error("blob_store_get_error", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "storage_error", "failed to load PDF artifact")
		return
	}

	sum := sha256.Sum256(data)
	actual := hex.EncodeToString(sum[:])
	writeJSON(w, http.StatusOK, domain.VerifyDocumentResponse{
		DocumentID:     doc.ID,
		DocType:        doc.DocType,
		Version:        doc.Version,
		ExpectedSHA256: doc.SHA256Hash,
		ActualSHA256:   actual,
		Verified:       strings.EqualFold(actual, doc.SHA256Hash),
		SizeBytes:      len(data),
		CheckedAt:      time.Now().UTC(),
	})
}

func (h *Handlers) ListAuditLogs(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	logs, err := h.store.ListAuditLogs(r.Context(), p.FirmID, limit)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"audit_logs": logs})
}

func (h *Handlers) TestSecretScan(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "clean",
		"code":    "ZERO_CUSTODY_PASS",
		"message": "Payload passed zero-custody inspection.",
	})
}

func (h *Handlers) IssueSignerChallenge(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}

	var input domain.SignerChallengeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	if !validSignerRoles[input.SignerRole] {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "invalid signer_role")
		return
	}
	if input.SignerType != "" && !validSignerTypes[input.SignerType] {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "invalid signer_type")
		return
	}

	resp, err := h.store.IssueSignerChallenge(r.Context(), p.FirmID, caseID, p.UserID, input)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (h *Handlers) VerifySignerSignature(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	signerID, err := uuid.Parse(chi.URLParam(r, "signerId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "signer id must be a valid UUID")
		return
	}

	var input domain.VerifySignerInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	if strings.TrimSpace(input.Signature) == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "signature is required")
		return
	}

	signer, err := h.store.VerifySignerSignature(r.Context(), p.FirmID, caseID, signerID, p.UserID, input.Signature)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, signer)
}

func (h *Handlers) DeployVault(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}

	var input domain.DeployVaultInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	txHash := strings.TrimSpace(input.DeploymentTxHash)
	if len(txHash) != 66 || !strings.HasPrefix(txHash, "0x") {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "deployment_tx_hash must be a 0x-prefixed 64-hex hash")
		return
	}

	vault, err := h.store.FinalizeVaultDeployment(r.Context(), p.FirmID, caseID, p.UserID, input)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, vault)
}

func (h *Handlers) GetVaultBalance(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	vaultID, err := uuid.Parse(chi.URLParam(r, "vaultId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "vault id must be a valid UUID")
		return
	}
	vault, err := h.store.GetVaultByID(r.Context(), p.FirmID, caseID, vaultID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	bal := h.balanceReader.ReadVaultBalance(r.Context(), vault)
	writeJSON(w, http.StatusOK, bal)
}

func (h *Handlers) handleStoreErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
	case errors.Is(err, store.ErrInvalidTransition):
		writeError(w, http.StatusUnprocessableEntity, "invalid_transition", err.Error())
	case errors.Is(err, store.ErrInvitationExpired):
		writeError(w, http.StatusGone, "invitation_expired", err.Error())
	case errors.Is(err, store.ErrInvitationUsed):
		writeError(w, http.StatusGone, "invitation_already_accepted", err.Error())
	case errors.Is(err, store.ErrChallengeMissing):
		writeError(w, http.StatusUnprocessableEntity, "challenge_missing", err.Error())
	case errors.Is(err, store.ErrChallengeExpired):
		writeError(w, http.StatusGone, "challenge_expired", err.Error())
	case errors.Is(err, store.ErrSignatureMismatch):
		writeError(w, http.StatusUnprocessableEntity, "signature_mismatch", err.Error())
	case errors.Is(err, store.ErrUnverifiedSigners):
		writeError(w, http.StatusUnprocessableEntity, "unverified_signers", err.Error())
	case errors.Is(err, store.ErrVaultNotVerified):
		writeError(w, http.StatusUnprocessableEntity, "vault_not_verified", err.Error())
	case errors.Is(err, store.ErrCaseLocked):
		writeError(w, http.StatusUnprocessableEntity, "case_locked", err.Error())
	case errors.Is(err, store.ErrSignersRequired):
		writeError(w, http.StatusUnprocessableEntity, "signers_required", err.Error())
	case errors.Is(err, store.ErrVaultAlreadyDeployed):
		writeError(w, http.StatusConflict, "vault_already_deployed", err.Error())
	case errors.Is(err, store.ErrDuplicateSignerAddress):
		writeError(w, http.StatusConflict, "duplicate_signer_address", err.Error())
	case errors.Is(err, store.ErrInvalidAddress):
		writeError(w, http.StatusUnprocessableEntity, "invalid_address", err.Error())
	case errors.Is(err, store.ErrCheckInClosed):
		writeError(w, http.StatusConflict, "check_in_closed", err.Error())
	default:
		h.logger.Error("store_error", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "internal_error", "an internal error occurred")
	}
}

// --- Phase 5: Annual Check-Ins, Audit Exports & Stripe Billing ---

func (h *Handlers) ScheduleCheckIn(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	var input domain.ScheduleCheckInInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	if input.VaultSignerID == uuid.Nil {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "vault_signer_id is required")
		return
	}
	ci, err := h.store.ScheduleCheckIn(r.Context(), p.FirmID, caseID, p.UserID, input)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ci)
}

func (h *Handlers) IssueCheckInChallenge(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	checkInID, err := uuid.Parse(chi.URLParam(r, "checkInId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "check-in id must be a valid UUID")
		return
	}
	resp, err := h.store.IssueCheckInChallenge(r.Context(), p.FirmID, caseID, checkInID, p.UserID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) VerifyCheckInSignature(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	checkInID, err := uuid.Parse(chi.URLParam(r, "checkInId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "check-in id must be a valid UUID")
		return
	}
	var input domain.VerifyCheckInInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	if strings.TrimSpace(input.Signature) == "" {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "signature is required")
		return
	}
	resp, err := h.store.VerifyCheckInSignature(r.Context(), p.FirmID, caseID, checkInID, p.UserID, input.Signature)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handlers) SkipCheckIn(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	caseID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "trust case id must be a valid UUID")
		return
	}
	checkInID, err := uuid.Parse(chi.URLParam(r, "checkInId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_id", "check-in id must be a valid UUID")
		return
	}
	ci, err := h.store.SkipCheckIn(r.Context(), p.FirmID, caseID, checkInID, p.UserID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ci)
}

func (h *Handlers) SweepCheckIns(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	res, err := h.store.SweepOverdueCheckIns(r.Context(), &p.FirmID, time.Now().UTC())
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func sanitizeCSVCell(v string) string {
	if v == "" {
		return ""
	}
	switch v[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + v
	default:
		return v
	}
}

func (h *Handlers) ExportAuditLogs(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))
	if format == "" {
		format = "csv"
	}
	if format != "csv" && format != "json" {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "format must be csv or json")
		return
	}
	limit := 500
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 1000 {
			limit = n
		}
	}
	var caseIDPtr *uuid.UUID
	if rawCase := strings.TrimSpace(r.URL.Query().Get("case_id")); rawCase != "" {
		parsed, err := uuid.Parse(rawCase)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid_id", "case_id must be a valid UUID")
			return
		}
		caseIDPtr = &parsed
	}

	firm, err := h.store.GetFirmByID(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	logs, err := h.store.ListAuditLogsFiltered(r.Context(), p.FirmID, caseIDPtr, limit)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}

	now := time.Now().UTC()
	var (
		body        []byte
		contentType string
	)
	if format == "csv" {
		var buf bytes.Buffer
		cw := csv.NewWriter(&buf)
		_ = cw.Write([]string{"id", "firm_id", "trust_case_id", "actor_user_id", "action", "created_at", "metadata_json"})
		for _, l := range logs {
			tcStr := ""
			if l.TrustCaseID != nil {
				tcStr = l.TrustCaseID.String()
			}
			actorStr := ""
			if l.ActorUserID != nil {
				actorStr = l.ActorUserID.String()
			}
			metaJSON, _ := json.Marshal(l.Metadata)
			_ = cw.Write([]string{
				sanitizeCSVCell(l.ID.String()),
				sanitizeCSVCell(l.FirmID.String()),
				sanitizeCSVCell(tcStr),
				sanitizeCSVCell(actorStr),
				sanitizeCSVCell(l.Action),
				sanitizeCSVCell(l.CreatedAt.UTC().Format(time.RFC3339)),
				sanitizeCSVCell(string(metaJSON)),
			})
		}
		cw.Flush()
		if err := cw.Error(); err != nil {
			writeError(w, http.StatusInternalServerError, "export_error", "failed to generate CSV export")
			return
		}
		body = buf.Bytes()
		contentType = "text/csv; charset=utf-8"
	} else {
		payload := map[string]any{
			"firm_id":     firm.ID,
			"firm_name":   firm.Name,
			"case_id":     caseIDPtr,
			"exported_at": now.Format(time.RFC3339),
			"format":      "json",
			"count":       len(logs),
			"audit_logs":  logs,
		}
		encoded, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			writeError(w, http.StatusInternalServerError, "export_error", "failed to generate JSON export")
			return
		}
		body = encoded
		contentType = "application/json; charset=utf-8"
	}

	sum := sha256.Sum256(body)
	digest := hex.EncodeToString(sum[:])

	_, _ = h.store.AppendAuditLog(r.Context(), domain.AuditLog{
		FirmID:      p.FirmID,
		TrustCaseID: caseIDPtr,
		ActorUserID: &p.UserID,
		Action:      "audit.exported",
		Metadata: map[string]any{
			"format":      format,
			"row_count":   len(logs),
			"sha256_hash": digest,
		},
		CreatedAt: now,
	})

	fileName := fmt.Sprintf("crypto-trust-audit-%s-%s.%s", firm.Slug, now.Format("20060102"), format)
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+fileName+`"`)
	w.Header().Set("X-Export-SHA256", digest)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (h *Handlers) GetBillingSummary(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	firm, err := h.store.GetFirmByID(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	cases, err := h.store.ListTrustCases(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h.billing.Summary(firm, cases))
}

func (h *Handlers) CreateCheckoutSession(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	var input domain.CreateCheckoutSessionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "request body must be valid JSON")
		return
	}
	firm, err := h.store.GetFirmByID(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	cases, err := h.store.ListTrustCases(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	activeCount := billing.CountActiveBillableCases(cases)
	sess, err := h.billing.CreateCheckoutSession(r.Context(), firm, strings.TrimSpace(input.Plan), activeCount)
	if err != nil {
		switch {
		case errors.Is(err, billing.ErrInvalidPlan):
			writeError(w, http.StatusUnprocessableEntity, "invalid_plan", err.Error())
		case errors.Is(err, billing.ErrBillingDisabled):
			writeError(w, http.StatusConflict, "billing_disabled", err.Error())
		default:
			h.logger.Error("stripe_checkout_error", "error", err.Error())
			writeError(w, http.StatusBadGateway, "billing_provider_error", "failed to create Stripe Checkout session")
		}
		return
	}
	_, _ = h.store.AppendAuditLog(r.Context(), domain.AuditLog{
		FirmID:      p.FirmID,
		ActorUserID: &p.UserID,
		Action:      "billing.checkout_initiated",
		Metadata:    map[string]any{"plan": sess.Plan, "active_billable_cases": activeCount},
	})
	writeJSON(w, http.StatusCreated, sess)
}

func (h *Handlers) CreatePortalSession(w http.ResponseWriter, r *http.Request) {
	p, ok := auth.PrincipalFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
		return
	}
	firm, err := h.store.GetFirmByID(r.Context(), p.FirmID)
	if err != nil {
		h.handleStoreErr(w, err)
		return
	}
	sess, err := h.billing.CreatePortalSession(r.Context(), firm)
	if err != nil {
		switch {
		case errors.Is(err, billing.ErrBillingDisabled):
			writeError(w, http.StatusConflict, "billing_disabled", err.Error())
		case errors.Is(err, billing.ErrNoStripeCustomer):
			writeError(w, http.StatusUnprocessableEntity, "no_stripe_customer", err.Error())
		default:
			h.logger.Error("stripe_portal_error", "error", err.Error())
			writeError(w, http.StatusBadGateway, "billing_provider_error", "failed to create Stripe billing portal session")
		}
		return
	}
	writeJSON(w, http.StatusOK, sess)
}

func (h *Handlers) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_payload", "failed to read webhook body")
		return
	}
	sig := r.Header.Get("Stripe-Signature")
	upd, err := h.billing.VerifyAndParseWebhook(payload, sig)
	if err != nil {
		switch {
		case errors.Is(err, billing.ErrWebhookUnconfigured):
			writeError(w, http.StatusServiceUnavailable, "billing_webhook_unconfigured", err.Error())
		default:
			writeError(w, http.StatusBadRequest, "invalid_webhook_signature", err.Error())
		}
		return
	}
	if upd.ShouldApply {
		var custPtr *string
		if upd.StripeCustomerID != "" {
			c := upd.StripeCustomerID
			custPtr = &c
		}
		if _, err := h.store.UpdateFirmBilling(r.Context(), upd.FirmID, upd.SubscriptionStatus, custPtr); err != nil {
			h.logger.Warn("stripe_webhook_apply_failed", "event", upd.EventType, "error", err.Error())
		} else {
			_, _ = h.store.AppendAuditLog(r.Context(), domain.AuditLog{
				FirmID: upd.FirmID,
				Action: "billing.webhook_processed",
				Metadata: map[string]any{
					"event_type":          upd.EventType,
					"subscription_status": upd.SubscriptionStatus,
				},
			})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"received": true, "event_type": upd.EventType})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{
		"error":   code,
		"message": message,
	})
}
