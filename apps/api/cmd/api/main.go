package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/billing"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/docstore"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/ethrpc"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/httpapi"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/store"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	port := envOrDefault("PORT", "8080")
	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	sandboxMode := strings.EqualFold(os.Getenv("SANDBOX_MODE"), "true") || dbURL == ""

	var (
		dataStore store.Store
		pool      *pgxpool.Pool
	)

	if dbURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var err error
		pool, err = pgxpool.New(ctx, dbURL)
		if err != nil {
			logger.Error("postgres_connect_failed", "error", err.Error())
			os.Exit(1)
		}
		if err := pool.Ping(ctx); err != nil {
			logger.Error("postgres_ping_failed", "error", err.Error())
			os.Exit(1)
		}
		dataStore = store.NewPostgresStore(pool)
		logger.Info("store_initialized", "mode", "postgres")
	} else {
		dataStore = store.NewMemorySandboxStore()
		logger.Info("store_initialized", "mode", "sandbox_memory")
	}
	if pool != nil {
		defer pool.Close()
	}

	var origins []string
	if raw := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); raw != "" {
		for _, part := range strings.Split(raw, ",") {
			if o := strings.TrimSpace(part); o != "" {
				origins = append(origins, o)
			}
		}
	}

	evmRPCURL := strings.TrimSpace(os.Getenv("EVM_RPC_URL"))
	balanceReader := ethrpc.NewBalanceReader(evmRPCURL)
	if evmRPCURL != "" {
		logger.Info("eth_balance_reader_initialized", "source", "live_rpc")
	} else {
		logger.Info("eth_balance_reader_initialized", "source", "sandbox_simulated")
	}

	var blobStore docstore.BlobStore
	if docsDir := strings.TrimSpace(os.Getenv("DOCUMENTS_DIR")); docsDir != "" {
		ls, err := docstore.NewLocalDirStore(docsDir)
		if err != nil {
			logger.Error("docstore_init_failed", "error", err.Error())
			os.Exit(1)
		}
		blobStore = ls
		logger.Info("docstore_initialized", "mode", "local_dir", "dir", docsDir)
	} else {
		blobStore = docstore.NewMemoryBlobStore()
		logger.Info("docstore_initialized", "mode", "memory")
	}

	billingEnabled := strings.EqualFold(os.Getenv("BILLING_ENABLED"), "true")
	billingSvc := billing.NewService(billing.Config{
		Enabled:               billingEnabled,
		SecretKey:             strings.TrimSpace(os.Getenv("STRIPE_SECRET_KEY")),
		WebhookSecret:         strings.TrimSpace(os.Getenv("STRIPE_WEBHOOK_SECRET")),
		PaygCasePriceID:       strings.TrimSpace(os.Getenv("STRIPE_PAYG_CASE_PRICE_ID")),
		FirmProMonthlyPriceID: strings.TrimSpace(os.Getenv("STRIPE_FIRM_PRO_MONTHLY_PRICE_ID")),
		FirmProCasePriceID:    strings.TrimSpace(os.Getenv("STRIPE_FIRM_PRO_CASE_PRICE_ID")),
		SuccessURL:            strings.TrimSpace(os.Getenv("STRIPE_SUCCESS_URL")),
		CancelURL:             strings.TrimSpace(os.Getenv("STRIPE_CANCEL_URL")),
		PortalReturnURL:       strings.TrimSpace(os.Getenv("STRIPE_PORTAL_RETURN_URL")),
	})
	logger.Info("billing_initialized", "enabled", billingSvc.Enabled(), "mode", billingSvc.Mode())

	staticDir := strings.TrimSpace(os.Getenv("STATIC_DIR"))
	if staticDir != "" {
		logger.Info("static_spa_enabled", "dir", staticDir)
	}

	router := httpapi.NewRouter(httpapi.Config{
		Store:              dataStore,
		BlobStore:          blobStore,
		BalanceReader:      balanceReader,
		Billing:            billingSvc,
		StaticDir:          staticDir,
		Logger:             logger,
		SandboxMode:        sandboxMode,
		AllowedCORSOrigins: origins,
	})

	sweepInterval := time.Hour
	if rawInterval := strings.TrimSpace(os.Getenv("CHECKIN_SWEEP_INTERVAL")); rawInterval != "" {
		if parsed, err := time.ParseDuration(rawInterval); err == nil && parsed > 0 {
			sweepInterval = parsed
		}
	}
	sweepCtx, sweepCancel := context.WithCancel(context.Background())
	defer sweepCancel()
	go func() {
		ticker := time.NewTicker(sweepInterval)
		defer ticker.Stop()
		for {
			select {
			case <-sweepCtx.Done():
				return
			case <-ticker.C:
				res, err := dataStore.SweepOverdueCheckIns(sweepCtx, nil, time.Now().UTC())
				if err != nil {
					logger.Warn("checkin_sweep_failed", "error", err.Error())
					continue
				}
				if res.MarkedOverdue > 0 || res.CasesFlaggedDue > 0 {
					logger.Info("checkin_sweep_completed",
						"marked_overdue", res.MarkedOverdue,
						"cases_flagged_due", res.CasesFlaggedDue,
					)
				}
			}
		}
	}()

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Info("server_starting", "addr", srv.Addr, "sandbox_mode", sandboxMode)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server_failed", "error", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	sweepCancel()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	logger.Info("server_stopped")
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}
