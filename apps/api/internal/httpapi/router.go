package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/auth"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/billing"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/docstore"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/ethrpc"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/guardrails"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/pdfgen"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/store"
)

type Config struct {
	Store              store.Store
	BlobStore          docstore.BlobStore
	BalanceReader      *ethrpc.BalanceReader
	Billing            *billing.Service
	StaticDir          string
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

	blobStore := cfg.BlobStore
	if blobStore == nil {
		blobStore = docstore.NewMemoryBlobStore()
	}

	balanceReader := cfg.BalanceReader
	if balanceReader == nil {
		balanceReader = ethrpc.NewBalanceReader("")
	}

	billingSvc := cfg.Billing
	if billingSvc == nil {
		billingSvc = billing.NewService(billing.Config{Enabled: false})
	}

	// Render real PDFs for pre-seeded sandbox documents so Download & Verify work out of the box.
	if cfg.SandboxMode && cfg.Store.Mode() == "sandbox" {
		seedSandboxDocumentBlobs(context.Background(), cfg.Store, blobStore, logger)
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
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Sandbox-Firm", "X-Sandbox-Role", "Stripe-Signature"},
		ExposedHeaders:   []string{"X-Document-SHA256", "X-Export-SHA256", "Content-Disposition"},
		AllowCredentials: false,
		MaxAge:           300,
	}))
	// Zero-custody secret scanner runs globally before any mutating handler.
	r.Use(guardrails.SecretScannerMiddleware)

	h := &Handlers{
		store:         cfg.Store,
		blobStore:     blobStore,
		balanceReader: balanceReader,
		billing:       billingSvc,
		logger:        logger,
		sandboxMode:   cfg.SandboxMode,
	}

	r.Get("/health", h.Health)

	// Public magic-link token routes (still protected by SecretScannerMiddleware).
	r.Get("/api/v1/invitations/{token}", h.GetInvitationPreview)
	r.Post("/api/v1/invitations/{token}/accept", h.AcceptInvitation)

	// Public Stripe webhook route (verified via Stripe HMAC signature).
	r.Post("/api/v1/billing/webhook", h.HandleStripeWebhook)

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

		// Phase 4: Versioned Legal Exhibit PDFs & SHA-256 Integrity Verification
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Post("/trust-cases/{id}/documents/generate", h.GenerateDocument)
		api.Get("/trust-cases/{id}/documents/{docId}/download", h.DownloadDocument)
		api.Get("/trust-cases/{id}/documents/{docId}/verify", h.VerifyDocument)

		// Phase 5: Annual Check-Ins, Overdue Sweep, Audit Exports & Stripe Billing
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Post("/trust-cases/{id}/check-ins", h.ScheduleCheckIn)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient, domain.RoleSuccessor)).
			Post("/trust-cases/{id}/check-ins/{checkInId}/challenge", h.IssueCheckInChallenge)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney, domain.RoleClient, domain.RoleSuccessor)).
			Post("/trust-cases/{id}/check-ins/{checkInId}/verify", h.VerifyCheckInSignature)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Post("/trust-cases/{id}/check-ins/{checkInId}/skip", h.SkipCheckIn)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Post("/check-ins/sweep", h.SweepCheckIns)

		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Get("/audit-logs", h.ListAuditLogs)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Get("/audit-logs/export", h.ExportAuditLogs)

		api.With(auth.RequireRoles(domain.RoleFirmAdmin, domain.RoleAttorney)).
			Get("/billing/summary", h.GetBillingSummary)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin)).
			Post("/billing/checkout-session", h.CreateCheckoutSession)
		api.With(auth.RequireRoles(domain.RoleFirmAdmin)).
			Post("/billing/portal-session", h.CreatePortalSession)

		api.Post("/guardrails/test-scan", h.TestSecretScan)
	})

	if cfg.StaticDir != "" {
		r.NotFound(spaFileHandler(cfg.StaticDir).ServeHTTP)
	}

	return r
}

func seedSandboxDocumentBlobs(ctx context.Context, s store.Store, blobStore docstore.BlobStore, logger *slog.Logger) {
	firms, err := s.ListFirms(ctx)
	if err != nil {
		return
	}
	for _, firm := range firms {
		cases, err := s.ListTrustCases(ctx, firm.ID)
		if err != nil {
			continue
		}
		for _, tc := range cases {
			detail, err := s.GetTrustCaseDetail(ctx, firm.ID, tc.ID)
			if err != nil {
				continue
			}
			for _, doc := range detail.Documents {
				if _, err := blobStore.Get(ctx, doc.StoragePath); err == nil {
					continue
				}
				pdfBytes, hash, err := pdfgen.Render(doc.DocType, doc.Version, firm, detail)
				if err != nil {
					logger.Warn("seed_pdf_render_failed", "doc_id", doc.ID.String(), "error", err.Error())
					continue
				}
				if err := blobStore.Put(ctx, doc.StoragePath, pdfBytes); err != nil {
					logger.Warn("seed_pdf_store_failed", "doc_id", doc.ID.String(), "error", err.Error())
					continue
				}
				_ = s.UpdateDocumentHash(ctx, firm.ID, tc.ID, doc.ID, hash)
			}
		}
	}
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
