package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/auth"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/ethrpc"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/guardrails"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/store"
)

type Config struct {
	Store              store.Store
	BalanceReader      *ethrpc.BalanceReader
	Logger             *slog.Logger
	SandboxMode        bool
	AllowedCORSOrigins []string
	TokenVerifier      auth.TokenVerifier
}

func NewRouter(cfg Config) http.Handler {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	balanceReader := cfg.BalanceReader
	if balanceReader == nil {
		balanceReader = ethrpc.NewBalanceReader("")
	}

	origins := cfg.AllowedCORSOrigins
	if len(origins) == 0 {
		origins = []string{"http://localhost:5173", "http://127.0.0.1:5173"}
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(requestLogger(logger))
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   origins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Sandbox-Firm", "X-Sandbox-Role"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	// Zero-custody secret scanner runs globally before any mutating handler.
	r.Use(guardrails.SecretScannerMiddleware)

	h := &Handlers{
		store:         cfg.Store,
		balanceReader: balanceReader,
		logger:        logger,
		sandboxMode:   cfg.SandboxMode,
	}

	r.Get("/health", h.Health)

	// Public magic-link token routes (still protected by SecretScannerMiddleware).
	r.Get("/api/v1/invitations/{token}", h.GetInvitationPreview)
	r.Post("/api/v1/invitations/{token}/accept", h.AcceptInvitation)

	r.Route("/api/v1", func(api chi.Router) {
		api.Use(auth.Middleware(cfg.Store, cfg.SandboxMode, cfg.TokenVerifier))

		api.Get("/firms", h.ListFirms)
		api.Get("/firms/current", h.GetCurrentFirm)

		api.Get("/trust-cases", h.ListTrustCases)
		api.Get("/trust-cases/{id}", h.GetTrustCase)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Post("/trust-cases", h.CreateTrustCase)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Patch("/trust-cases/{id}/status", h.UpdateTrustCaseStatus)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Post("/trust-cases/{id}/invitations", h.CreateInvitation)

		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient)).
			Post("/trust-cases/{id}/assets", h.AddAssetInventory)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient)).
			Delete("/trust-cases/{id}/assets/{assetId}", h.DeleteAssetInventory)

		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient, domain.RoleSuccessor)).
			Put("/trust-cases/{id}/signers/{signerId}/encrypted-hint", h.UpdateSignerEncryptedHint)

		// Phase 3: EIP-191 Signer Verification, Safe Deployment & Read-Only Balances
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient, domain.RoleSuccessor)).
			Post("/trust-cases/{id}/signers/challenge", h.IssueSignerChallenge)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient, domain.RoleSuccessor)).
			Post("/trust-cases/{id}/signers/{signerId}/verify", h.VerifySignerSignature)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient)).
			Post("/trust-cases/{id}/vaults/deploy", h.DeployVault)
		api.Get("/trust-cases/{id}/vaults/{vaultId}/balance", h.GetVaultBalance)

		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Get("/audit-logs", h.ListAuditLogs)

		api.Post("/guardrails/test-scan", h.TestSecretScan)
	})

	return r
}

// requestLogger logs metadata only (never request bodies or secrets).
func requestLogger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			start := time.Now()
			next.ServeHTTP(ww, r)
			logger.Info("http_request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration_ms", time.Since(start).Milliseconds(),
				"request_id", middleware.GetReqID(r.Context()),
			)
		})
	}
}
