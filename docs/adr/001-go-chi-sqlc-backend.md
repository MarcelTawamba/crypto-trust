# ADR 001: Go (`chi` + `pgx/v5` + `sqlc`) Backend Over Node/Fastify

- **Status:** Accepted
- **Date:** 2026-12-30

## Context

Crypto Trust is a security-sensitive, non-custodial B2B2C workflow API that coordinates law-firm tenants, cryptographic EIP-191 signer verification, SHA-256 document fingerprinting, and active secret-rejection guardrails. It runs serverless on Google Cloud Run with a solo-founder operational budget.

## Decision

Build `apps/api` in **Go 1.23+** using:
- `go-chi/chi/v5` for lightweight, idiomatic `net/http` routing and middleware composition.
- `jackc/pgx/v5` + `sqlc` for compile-time type-safe PostgreSQL access with zero ORM magic.
- `golang-migrate` SQL files for versioned schema migrations.
- `go-ethereum` (`crypto`, `accounts`, `ethclient`) in Phase 3 for server-side EIP-191 `ecrecover` and read-only balance queries.
- OpenAPI 3.1 (`api/openapi.yaml`) as the contract boundary with the React + TypeScript frontend (`apps/web`).

## Rationale

1. **Small static binary & fast cold starts:** Distroless Go containers scale to zero cleanly on Cloud Run with minimal memory overhead.
2. **Explicit security boundaries:** Request middleware (zero-custody secret scanning, tenant `firm_id` scoping, RBAC) is linear, auditable, and easy to unit/fuzz test with `-race`.
3. **Zero ORM surprises:** `sqlc` guarantees every tenant-scoped query requires an explicit `firm_id` parameter checked by the Go compiler.
4. **Native crypto ergonomics:** Standard library `crypto/sha256`, `log/slog`, and `go-ethereum` cover hashing, structured logging (without leaking bodies), and signature recovery cleanly.

## Trade-offs

- Slightly more boilerplate than full-stack TypeScript (no runtime sharing of Zod schemas between API and UI); mitigated by keeping `api/openapi.yaml` concise and testing both layers against shared invariant cases.
