# Crypto Trust — Zero-Custody B2B2C Estate Workflow Platform

A white-labeled workflow portal bridging **legal estate trusts** with **non-custodial `2-of-3` multi-sig vaults** — built with **Go (`chi`, `pgx/v5`, `sqlc`)**, **React + Vite + TypeScript**, **PostgreSQL 16**, and **zero-custody API guardrails**.

- **Architecture & Build Spec:** [`crypto-trust-b2b2c-antigravity-spec.md`](./crypto-trust-b2b2c-antigravity-spec.md)
- **Plain-English Primer:** [`product-primer-and-concepts.md`](./product-primer-and-concepts.md)
- **OpenAPI 3.1 Contract:** [`api/openapi.yaml`](./api/openapi.yaml)
- **ADRs:** [`docs/adr/`](./docs/adr/)

## Phase 1 Highlights

- **Hardened 11-table PostgreSQL schema** (`apps/api/db/migrations/000001_initial_schema.up.sql`) with chain-family-aware `vaults` (`evm` | `bitcoin`), decoupled `users` / `firm_memberships`, server-blind `encrypted_location_hint` JSONB envelopes, and an append-only `audit_logs` immutability trigger.
- **Active Zero-Custody Guardrail Middleware** (`apps/api/internal/guardrails/secret_scanner.go`) inspecting JSON request bodies and failing closed with `422 ZERO_CUSTODY_VIOLATION` on BIP-39 mnemonics (official 2,048-word English dictionary), 64-hex private keys (with explicit field allowlist for hashes/signatures), `xprv`/`yprv`/`zprv`/`tprv` strings, PEM private keys, and forbidden key names — never echoing or logging rejected payloads.
- **Multi-Tenant RBAC Isolation** enforcing `firm_id` scoping on every store method, verified by unit and HTTP integration tests.
- **White-Label Attorney Portal** (`apps/web`) with live firm theme switching (`--firm-primary`), Trust Case drawer with server-blind AES-256-GCM ciphertext inspection, an interactive **Zero-Custody Guardrail Lab**, Audit Trail, and Architecture Overview.

## Quickstart (Zero-Dependency Sandbox Mode)

No Docker required for Phase 1 exploration — when `DATABASE_URL` is unset, the Go API boots with a thread-safe, pre-seeded in-memory multi-tenant store (`Apex Estate Counsel LLP` & `Harbor Trust & Fiduciary`).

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

> **Legal Notice:** Draft software workflow tool only. Not legal, tax, or investment advice. Zero private keys, seed phrases, or plaintext physical storage hints are modeled, logged, or stored.
