package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/auth"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/store"
)

type Handlers struct {
	store       store.Store
	logger      *slog.Logger
	sandboxMode bool
}

var validTopologies = map[string]bool{
	domain.TopologyGrantorMajority:      true,
	domain.TopologyCollaborativeAdvisor: true,
	domain.TopologyTimelockedRecovery:   true,
}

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
	// If SecretScannerMiddleware allowed the request through, payload is clean.
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "clean",
		"code":    "ZERO_CUSTODY_PASS",
		"message": "Payload passed zero-custody inspection.",
	})
}

func (h *Handlers) handleStoreErr(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "resource not found")
		return
	}
	h.logger.Error("store_error", "error", err.Error())
	writeError(w, http.StatusInternalServerError, "internal_error", "an internal error occurred")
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
