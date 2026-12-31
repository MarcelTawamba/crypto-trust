# Crypto Trust — Zero-Custody B2B2C Estate Workflow Platform

A white-labeled workflow portal bridging **legal estate trusts** with **non-custodial `2-of-3` Safe multi-sig vaults** — built with **Go (`chi`, `pgx/v5`, `sqlc`, `go-ethereum`, `fpdf`, `stripe-go/v81`)**, **React + Vite + TypeScript**, **Web Crypto (`AES-256-GCM`)**, and **PostgreSQL 16**.

- **Architecture & Build Spec:** [`crypto-trust-b2b2c-antigravity-spec.md`](./crypto-trust-b2b2c-antigravity-spec.md)
- **Plain-English Primer:** [`product-primer-and-concepts.md`](./product-primer-and-concepts.md)
- **UI Walkthrough Guide (PDF):** [`docs/crypto-trust-ui-walkthrough-guide.pdf`](./docs/crypto-trust-ui-walkthrough-guide.pdf)
- **OpenAPI 3.1 Contract (`0.5.0`):** [`api/openapi.yaml`](./api/openapi.yaml)
- **ADRs:** [`docs/adr/`](./docs/adr/)

## What's Built (Phases 1–5)

1. **Phase 1 — Foundation & Zero-Custody Guardrails**
   - Hardened 11-table PostgreSQL schema (`apps/api/db/migrations/000001_initial_schema.up.sql`) with chain-family-aware `vaults` (`evm` | `bitcoin`), decoupled `users` / `firm_memberships`, server-blind `encrypted_location_hint` JSONB envelopes, and append-only `audit_logs` immutability trigger (`trg_audit_logs_immutable`).
   - Global `SecretScannerMiddleware` (`apps/api/internal/guardrails/secret_scanner.go`) rejecting BIP-39 mnemonics (official 2,048-word wordlist), 64-hex private keys (allowlisting tx/SHA-256 hashes), `xprv`/`yprv`/`zprv`/`tprv` strings, PEM private keys, and forbidden key names with `422` and zero payload echo.
   - Multi-tenant RBAC isolation scoping every store query by explicit `firm_id`.
2. **Phase 2 — Lifecycle, Magic Links & Client-Side Web Crypto**
   - Strict trust-case state machine (`draft → onboarding → vault_pending → active → check_in_due → triggered → archived`) with hard lockout invariants across both `MemorySandboxStore` and `PostgresStore`.
   - Single-use SHA-256-hashed magic-link invitations, `asset_inventory` intake, and browser-side **Web Crypto `AES-256-GCM` + `PBKDF2-SHA256` (600,000 iterations)** encryption so the server only ever stores ciphertext.
3. **Phase 3 — Non-Custodial `2-of-3` Safe Wizard & EIP-191 Proofs**
   - Guided 3-step Safe v1.4.1 wizard (`apps/web/src/components/SafeVaultWizard.tsx`) encoding `setup()` + `createProxyWithNonce()` calldata via `viem` on Base Sepolia.
   - Server-side Go EIP-191 `ecrecover` (`apps/api/internal/ethverify/eip191.go`) with single-use expiring nonces, anti-replay, duplicate-address guards, and read-only ETH/USDC balance reader (`go-ethereum/ethclient`).
4. **Phase 4 — SHA-256 Legal Exhibits & Sovereign Recovery Kit**
   - Pure-Go PDF engine (`go-pdf/fpdf`) generating versioned **Exhibit A (`digital_asset_schedule`)**, **Confidential Letter of Instruction (`letter_of_instruction`)**, and **Sovereign Recovery Kit (`sovereign_recovery_kit`)** pointing directly to `https://app.safe.global`.
   - `BlobStore` abstraction (`MemoryBlobStore` in sandbox, path-traversal-safe `LocalDirStore` via `DOCUMENTS_DIR`), `X-Document-SHA256` downloads, and live `/verify` integrity checks.
5. **Phase 5 — Annual Check-Ins, Audit Exports, Stripe Billing & Cloud Run**
   - Annual hardware-wallet check-in scheduler, EIP-191 proof-of-life challenge/verify (auto-scheduling next year's check-in & restoring `check_in_due → active`), and background overdue sweep (`CHECKIN_SWEEP_INTERVAL`).
   - Tamper-evident **CSV / JSON audit log export** (`GET /api/v1/audit-logs/export`) with `X-Export-SHA256` header and CSV formula-injection neutralization.
   - Feature-flagged **`stripe-go/v81` billing** (`Pay-As-You-Go: $0/mo + $249/case`, `Firm Pro: $99/mo + $149/case`), failing closed when `BILLING_ENABLED=false` and verifying `Stripe-Signature` HMAC webhooks.
   - Single-service distroless Docker build (`Dockerfile`) with strict SPA cache headers (`no-store` on `/`/`index.html`, `immutable` on `/assets/*`) and Google Cloud Run manifest (`deploy/cloudrun.yaml`).

## Quickstart (Zero-Dependency Sandbox Mode)

No Docker required for local exploration — when `DATABASE_URL` is unset, the Go API boots with a thread-safe, pre-seeded multi-tenant store (`Apex Estate Counsel LLP` & `Harbor Trust & Fiduciary`).

```bash
# Terminal 1 — Go API (http://localhost:8080)
make dev-api

# Terminal 2 — React Attorney Portal (http://localhost:5173)
make dev-web
```

## PostgreSQL Mode

```bash
make db-up
cd apps/api && DATABASE_URL="postgres://postgres:postgres@localhost:5432/crypto_trust?sslmode=disable" SANDBOX_MODE=true go run ./cmd/api
```

## Verification

```bash
make test
make build
```

## Deploy to Google Cloud Run (Public No-Login Sandbox Demo)

```bash
chmod +x deploy/deploy-cloudrun.sh
GCP_PROJECT_ID=your-gcp-project ./deploy/deploy-cloudrun.sh
```

> **Legal Notice:** Draft software workflow tool only. Not legal, tax, or investment advice. Zero private keys, seed phrases, or plaintext physical storage hints are modeled, logged, or stored.
