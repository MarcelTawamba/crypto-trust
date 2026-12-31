# Crypto Trust B2B2C — v2 Architecture & Build Spec (Go + React/TS)

> **Version:** v2 — Refined Architecture & Build Spec (Go Backend + React/TypeScript Frontend)  
> **Dual Purpose:**
> 1. **Real Zero-Custody Product:** A step-by-step engineering specification for a lean B2B2C crypto estate-planning & digital asset trust workflow platform — bridging legal trust deeds with non-custodial multi-sig vaults without ever touching private keys.
> 2. **Flagship `#buildInPublic` & Portfolio Showcase:** Designed to be built transparently in public (LinkedIn `#buildInPublic`) and featured as a flagship systems-engineering project on [`marceltawamba.github.io`](https://marceltawamba.github.io/), complete with verifiable security invariants, Architecture Decision Records (`docs/adr/`), and an interactive no-login Sandbox Demo Mode.

---

## 1. Product Vision, Positioning & Chain Scope

- **Target Customer (B2B):** Boutique, crypto-friendly estate-planning attorneys, independent CPAs, and small RIAs (1–10 person practices).
- **End User (B2C):** Their HNW/mass-affluent clients who hold ETH, stablecoins, ERC-20 tokens, or Bitcoin and want legally enforceable inheritance without handing custody to a bank or losing access to seed phrases.
- **Core Wedge:** A white-labeled workflow portal that bridges **existing paper/PDF trust deeds** with **non-custodial collaborative multi-sig vaults** (zero custody, zero regulatory trust charter required).
- **Market Positioning (vs. Unchained / Casa / Safe):**
  - Unchained and Casa sell consumer/institutional key-holding & vaulting subscriptions (predominantly Bitcoin-first) where the vendor often acts as one of the cosigners.
  - Safe provides raw smart-account infrastructure without legal-trust workflow, intake, or attorney documentation.
  - **Crypto Trust** sits in the *attorney-facing legal-workflow & documentation layer*: white-label firm portals, non-custodial key topologies where the firm/platform holds **zero keys**, encrypted asset schedules, cryptographic signer verification, SHA-256 PDF exhibits, and annual check-in compliance logs.
- **Chain Scope (Explicit Phasing):**
  - **Phase 1 (MVP — EVM-First):** Ethereum Mainnet, Base, and Arbitrum (tested on Base Sepolia first) via **Safe smart accounts** — zero custom Solidity, zero smart-contract audit cost.
  - **Phase 2 (Bitcoin Extension):** Native Bitcoin `2-of-3` output descriptors (P2WSH / Taproot) and PSBT coordination. The PostgreSQL schema is **chain-family-aware (`'evm' | 'bitcoin'`) from day 1** so adding Bitcoin requires zero destructive migrations.
- **Core Product Pillar — Sovereign Recovery / Zero Lock-In:**
  - Estate plans span 10–30 years; every attorney asks *"What if your startup disappears in 3 years?"*
  - Because vaults are standard on-chain Safe smart accounts, every generated Letter of Instruction includes a standalone **Sovereign Recovery Escape Hatch** with exact instructions to recover funds directly via `app.safe.global` (or a self-hosted Safe UI) even if this platform ceases to exist.
- **Non-Goals (MVP):**
  - Never take unilateral custody of client funds or hold majority signing keys.
  - Never provide automated legal or tax advice (licensed attorneys own the executed trust wrapper and disclaimers).
  - No DeFi yield strategies, NFT galleries, or native mobile apps in Phase 1.

---

## 2. Key Custody Topologies (Solving Attorney Liability & Live Collusion)

A naive `2-of-3` split of **`Grantor + Successor Trustee + Attorney`** breaks down immediately in real-world estate practice:
1. **Attorney malpractice & ethics refusal:** Most estate attorneys legally and contractually cannot hold client signing keys (malpractice insurance exclusions, bar ethics rules, firm continuity risk if an associate leaves or the firm closes).
2. **Live collusion risk:** In `Grantor + Successor + Attorney`, the Successor Trustee and Attorney hold a quorum (`2-of-3`) and could theoretically drain the vault *while the Grantor is still alive*.

To address this directly, `trust_cases.key_topology` models three explicit configurations:

| Topology | Key 1 | Key 2 | Key 3 | Attorney Holds | Live Collusion Risk | Status |
| :--- | :--- | :--- | :--- | :---: | :--- | :--- |
| **Model A: Grantor-Majority `2-of-3`** *(Default)* | Grantor Daily Hardware Wallet | Grantor Estate Backup (bank safe deposit box / estate vault, legally accessible upon death) | Successor Trustee Hardware Wallet (or Passkey) | **0 keys** | **None** — Grantor controls `2-of-3` while alive; Successor cannot spend unilaterally | **MVP Default** |
| **Model B: Collaborative Advisor `2-of-3`** *(Opt-in)* | Grantor Hardware Wallet | Successor Trustee Hardware Wallet | Independent Key-Agent / Trusted Advisor | **0 keys** *(unless explicitly contracted)* | Disclosed & accepted; relies on institutional/contractual separation | **MVP Opt-in** |
| **Model C: Time-Delayed Recovery** | Grantor Hardware Wallet (or `2-of-3`) | Safe Delay / Recovery Module (or BTC Miniscript/Liana) | Successor Trustee Trigger Key | **0 keys** | **Mitigated by timelock** — 30–90 day Grantor veto window before recovery executes | **Phase 2** |

---

## 3. Security Invariants & Threat Model

These invariants are enforced in code, database constraints, and automated CI tests — not just documentation.

### 3.1 Zero-Custody Invariant (Active Rejection, Not Just Policy)
- **Strictly forbidden anywhere in DB, logs, object storage, traces, or API payloads:** Private keys, BIP-39 mnemonic seed phrases, unencrypted `xpriv`/`tprv`/`zprv` extended private keys, exchange passwords/2FA codes, or signing credentials.
- **Stored on server:** Public wallet addresses, `xpub` / Safe contract addresses, Bitcoin output descriptors (Phase 2), signer roles, thresholds (`2-of-3`), EIP-191 verification proofs, encrypted location-hint blobs, and append-only audit logs.
- **Dual-layer active enforcement:**
  1. **Backend Go HTTP Middleware (`internal/guardrails/secret_scanner.go`):** Inspects incoming JSON request bodies (and fails closed with `422 Unprocessable Entity` without logging the rejected value) if payloads contain 12/24-word BIP-39 mnemonic sequences, 64-hex private-key strings (excluding allowlisted fields such as `deployment_tx_hash` and `sha256_hash`), or `xprv`/`yprv`/`zprv`/`tprv` prefixes.
  2. **Frontend Zod Validation:** Real-time inline client warnings before network submission so accidental pastes never leave the browser.
  3. **Automated `go test` Security Invariant Suite:** Fuzz/table-driven tests proving forbidden patterns are rejected and never echoed in structured logs or error responses.

### 3.2 "$5 Wrench Attack" Mitigation (Zero-Knowledge Client-Side Encryption)
- Pairing PII (client name/address) + live crypto balances + plaintext physical storage hints (*"Home safe behind painting"*, *"Chase safe deposit box #12"*) in one SaaS database creates a high-value breach and physical coercion target.
- **Mandatory Rule:** Physical storage location hints (`vault_signers.encrypted_location_hint`) and sensitive asset notes (`asset_inventory.encrypted_notes`) **must never be sent to or stored on the server in plaintext**.
- **Mechanism:** Encrypt in the browser using native **Web Crypto API (`AES-256-GCM` with `PBKDF2-SHA256`, ≥ 600,000 iterations, random 16-byte salt & 12-byte IV)** derived from a **Case Recovery Passphrase** stored offline in the physical trust binder (never sent to the backend).
- **Stored JSONB Envelope (server-blind):**
  ```json
  {
    "v": 1,
    "alg": "AES-256-GCM",
    "kdf": "PBKDF2-SHA256",
    "iterations": 600000,
    "salt": "<base64>",
    "iv": "<base64>",
    "ciphertext": "<base64>"
  }
  ```

### 3.3 Cryptographic Proof of Key Ownership (Anti-Typo)
- Never trust a manually pasted public address — a single checksum typo or wrong derivation path can permanently brick estate recovery.
- Every signer proves live control of their hardware wallet (or passkey) via a server-issued **EIP-191 / SIWE challenge** bound to `(trust_case_id, vault_id, signer_role, nonce, expires_at)`.
- The **Go API verifies the signature server-side** using `github.com/ethereum/go-ethereum/crypto` + `accounts.TextHash` (`crypto.SigToPub` / `ecrecover`), confirming the recovered address matches `vault_signers.wallet_address` and consuming the single-use nonce before stamping `verified_at`.

### 3.4 Sovereign Escape Hatch
- Every generated **Confidential Letter of Instruction** and **Sovereign Recovery Kit** embeds human-readable, platform-independent recovery steps pointing directly to `app.safe.global`, including exact `chain_id`, Safe contract address, Safe version, threshold, signer public addresses, and hardware-wallet labels.

---

## 4. High-Level System Architecture

```text
┌────────────────────────────────────────────────────────────────────────────┐
│  BROWSER TRUST BOUNDARY (React + Vite + TypeScript + Tailwind CSS)         │
│  ├── Firm Admin / Attorney Portal     ├── Client & Successor Portal        │
│  ├── wagmi + viem + Safe{Core} SDK    ├── Zod Secret-Input Guardrails      │
│  └── Web Crypto API (AES-256-GCM + PBKDF2) ──► plaintext hints STAY HERE  │
└────────────────────────────────────┬───────────────────────────────────────┘
                                     │ HTTPS (JSON / OpenAPI 3.1 + JWT)
                                     │ (Zero private keys, zero plaintext hints)
                                     ▼
┌────────────────────────────────────────────────────────────────────────────┐
│  GO API GATEWAY  (apps/api — Go 1.23+, Chi, pgx/v5, sqlc)                 │
│  ├── Secret-Scanner Guardrail Middleware (rejects BIP-39 / privkeys / xprv)│
│  ├── Auth & Multi-Tenant RBAC Middleware (firm_id isolation on EVERY query)│
│  ├── Trust Case, Invitation & Asset Inventory Service                      │
│  ├── EIP-191 / SIWE Signer Verifier (go-ethereum/crypto + TextHash)        │
│  ├── Safe Vault Metadata & Read-Only Balance Reader (go-ethereum/ethclient)│
│  ├── PDF Exhibit & Recovery Kit Generator (chromedp/Gotenberg + sha256)    │
│  └── Annual Check-In Scheduler & Append-Only Audit Log Service             │
└───────────┬────────────────────────┬────────────────────────┬──────────────┘
            │                        │                        │
            ▼                        ▼                        ▼
┌──────────────────────┐  ┌──────────────────────┐  ┌──────────────────────┐
│ PostgreSQL 16        │  │ Object Storage (GCS) │  │ EVM RPC Provider     │
│ (pgx + golang-migrate│  │ (versioned Exhibit A │  │ (Base Sepolia → Main │
│ metadata, pubkeys,   │  │ & Letter PDFs,       │  │ Alchemy / Infura /   │
│ AES-GCM ciphertexts, │  │ SHA-256 verified)    │  │ read-only ethclient) │
│ SIWE proofs, audits) │  │ local adapter in dev │  │                      │
└──────────────────────┘  └──────────────────────┘  └──────────────────────┘
```

---

## 5. Solo-Founder Tech Stack (Go + React/TypeScript)

| Layer | Technology | Rationale |
| :--- | :--- | :--- |
| **Frontend** | React + Vite + TypeScript + Tailwind CSS | Fast iteration, clean white-label theming via CSS variables, strong typing |
| **Backend API** | **Go 1.23+ (`chi` router + `pgx/v5` + `sqlc` + `golang-migrate`)** | Single static distroless binary, sub-second Cloud Run cold starts, compile-time type-safe SQL, explicit error handling & clean concurrency |
| **API Contract** | OpenAPI 3.1 (`api/openapi.yaml`) → `openapi-typescript` | Single source of truth connecting Go HTTP handlers and React/TS client types without Node on the backend |
| **Wallet & Smart Accounts (Client)** | `wagmi` + `viem` + `@safe-global/protocol-kit` | Battle-tested `2-of-3` Safe deployment on EVM (Ethereum / Base / Arbitrum); zero custom Solidity; future Safe Passkeys (EIP-7212) support for non-technical successors |
| **On-Chain Verify & Reads (Backend)** | `go-ethereum` (`crypto`, `accounts`, `ethclient`) | Native Go EIP-191 `ecrecover` verification for signer proofs + read-only ETH/ERC-20 balance checks |
| **Zero-Knowledge Client Crypto** | Browser **Web Crypto API** (`AES-256-GCM` + `PBKDF2-SHA256`) | Zero external crypto dependencies, hardware-accelerated, guarantees server never sees physical key locations |
| **Database** | PostgreSQL 16 (Docker Compose local → Cloud SQL / Neon) | Strong relational integrity, JSONB for encrypted envelopes & audit metadata, partial/unique constraints |
| **Auth & Multi-Tenancy** | Clerk Organizations (JWT verified in Go) + Local Dev Auth adapter | Built-in B2B org switching & RBAC; local Dev Auth enables instant frictionless Sandbox Demo mode |
| **PDF Generation** | `chromedp` (HTML/CSS → PDF) *or* Gotenberg sidecar + Go `crypto/sha256` | Crisp attorney-ready print layouts (Exhibit A, Letter of Instruction, Sovereign Recovery Kit) with deterministic integrity hashing |
| **Billing (Phase 5)** | Stripe Go SDK (`stripe-go`) | Feature-flagged billing: **Pay-As-You-Go** (`$0/mo + $249` per active trust case) or **Firm Pro** (`$99/mo + $149` per active trust case) |
| **Infra / Deploy** | Google Cloud Run (distroless Go image) + Secret Manager + GCS | Serverless scale-to-zero, tiny memory footprint, ~$0–$30/mo during beta |

---

## 6. Hardened PostgreSQL Data Model (11 Tables)

> **Zero-Custody Guarantee:** None of the tables below model private keys, BIP-39 mnemonics, `xpriv` strings, or plaintext physical location hints. Sensitive location pointers and notes accept **only** client-side AES-256-GCM JSONB envelopes.

```sql
-- Required for gen_random_uuid() on older PG setups (built-in in PG 13+)
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- 1. Law Firms / RIAs / CPAs (B2B Tenants)
CREATE TABLE firms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    brand_primary_color TEXT NOT NULL DEFAULT '#1E293B',
    logo_url TEXT,
    jurisdiction_state TEXT,                      -- e.g., 'TX', 'WY', 'DE', 'SD'
    subscription_status TEXT NOT NULL DEFAULT 'trialing'
        CHECK (subscription_status IN ('trialing', 'active', 'past_due', 'canceled')),
    stripe_customer_id TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 2. Global User Identities (Decoupled from a single firm so advisors/successors can span firms)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_auth_id TEXT UNIQUE NOT NULL,        -- Clerk user ID or local sandbox ID
    email TEXT UNIQUE NOT NULL,
    full_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 3. Firm Memberships & Tenant-Scoped Roles
CREATE TABLE firm_memberships (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role TEXT NOT NULL
        CHECK (role IN ('firm_admin', 'attorney', 'client', 'successor', 'advisor')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (firm_id, user_id)
);
CREATE INDEX idx_firm_memberships_user ON firm_memberships (user_id);

-- 4. Trust Cases (Core Workflow Object)
CREATE TABLE trust_cases (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    client_id UUID REFERENCES users(id) ON DELETE SET NULL,
    attorney_id UUID REFERENCES users(id) ON DELETE SET NULL,
    trust_name TEXT NOT NULL,                     -- e.g., "The Doe Family Revocable Trust"
    governing_state TEXT NOT NULL,                -- e.g., 'WY', 'DE', 'TX'
    key_topology TEXT NOT NULL DEFAULT 'grantor_majority_2_of_3'
        CHECK (key_topology IN (
            'grantor_majority_2_of_3',
            'collaborative_advisor_2_of_3',
            'timelocked_recovery'
        )),
    status TEXT NOT NULL DEFAULT 'draft'
        CHECK (status IN (
            'draft', 'onboarding', 'vault_pending', 'active',
            'check_in_due', 'triggered', 'archived'
        )),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_trust_cases_firm_status ON trust_cases (firm_id, status);

-- 5. Magic-Link Case Invitations (Clients, Successor Trustees, Advisors)
CREATE TABLE case_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    invited_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    email TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('client', 'successor', 'advisor')),
    token_hash TEXT UNIQUE NOT NULL,              -- SHA-256 hash of single-use invite token
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_case_invitations_case ON case_invitations (trust_case_id);

-- 6. Non-Vault Asset Inventory (Feeds Exhibit A: CEX accounts, standalone cold wallets)
CREATE TABLE asset_inventory (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    asset_category TEXT NOT NULL
        CHECK (asset_category IN ('exchange_account', 'hardware_wallet', 'software_wallet', 'other')),
    institution_or_label TEXT NOT NULL,           -- e.g., "Coinbase Prime", "Ledger Flex (Personal)"
    public_identifier TEXT,                       -- Public address or masked account ref (NEVER creds)
    network_hint TEXT,                            -- e.g., "Bitcoin", "Ethereum", "Base"
    encrypted_notes JSONB,                        -- Client-side AES-256-GCM envelope ONLY
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_asset_inventory_case ON asset_inventory (trust_case_id);

-- 7. Multi-Sig Vaults (Chain-Family-Aware, Non-Custodial Metadata Only)
CREATE TABLE vaults (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    chain_family TEXT NOT NULL DEFAULT 'evm'
        CHECK (chain_family IN ('evm', 'bitcoin')),
    chain_id INTEGER,                             -- EVM chain ID (1=ETH, 8453=Base, 84532=Base Sepolia); NULL for BTC
    vault_address TEXT NOT NULL,                  -- Safe contract address (or BTC primary receive address)
    descriptor TEXT,                              -- Nullable Bitcoin output descriptor (Phase 2)
    safe_version TEXT,                            -- e.g., '1.4.1'
    deployment_tx_hash TEXT,                      -- Allowlisted tx hash (excluded from privkey scanner)
    threshold INTEGER NOT NULL DEFAULT 2 CHECK (threshold >= 1),
    signer_count INTEGER NOT NULL DEFAULT 3 CHECK (signer_count >= threshold),
    is_verified BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (chain_family, chain_id, vault_address)
);
CREATE INDEX idx_vaults_case ON vaults (trust_case_id);

-- 8. Vault Signers (Role Mapping, Encrypted Hints & EIP-191 Cryptographic Proofs)
CREATE TABLE vault_signers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    vault_id UUID NOT NULL REFERENCES vaults(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    signer_role TEXT NOT NULL
        CHECK (signer_role IN ('grantor_primary', 'grantor_backup', 'successor_trustee', 'backup_advisor')),
    signer_type TEXT NOT NULL DEFAULT 'hardware_wallet'
        CHECK (signer_type IN ('hardware_wallet', 'passkey', 'eoa')),
    wallet_address TEXT NOT NULL,                 -- Public address ONLY (verified via EIP-191/SIWE)
    hardware_label TEXT,                          -- Non-sensitive label, e.g., "Ledger Flex #1"
    encrypted_location_hint JSONB,                -- Server-blind AES-256-GCM envelope (NO plaintext locations)
    verification_nonce TEXT,                      -- Single-use EIP-191/SIWE challenge nonce
    verification_expires_at TIMESTAMPTZ,
    verification_signature TEXT,                  -- Hex signature proving control of wallet_address
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (vault_id, wallet_address)
);
CREATE INDEX idx_vault_signers_vault ON vault_signers (vault_id);

-- 9. Generated Legal Schedules & Recovery Documents (Versioned + SHA-256 Fingerprinted)
CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    doc_type TEXT NOT NULL
        CHECK (doc_type IN ('digital_asset_schedule', 'letter_of_instruction', 'sovereign_recovery_kit')),
    storage_path TEXT NOT NULL,                   -- GCS object path (or local dev storage key)
    sha256_hash TEXT NOT NULL,                    -- 64-hex SHA-256 integrity fingerprint
    version INTEGER NOT NULL DEFAULT 1,
    generated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (trust_case_id, doc_type, version)
);
CREATE INDEX idx_documents_case ON documents (trust_case_id);

-- 10. Annual Hardware-Wallet Check-Ins (Proof-of-Life & Key-Readiness Compliance)
CREATE TABLE check_ins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    vault_signer_id UUID NOT NULL REFERENCES vault_signers(id) ON DELETE CASCADE,
    due_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    verification_nonce TEXT,
    verification_signature TEXT,                  -- Signed EIP-191 challenge confirming wallet still accessible
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'completed', 'overdue', 'skipped')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_check_ins_due ON check_ins (status, due_at);

-- 11. Append-Only Immutable Audit Log
-- NOTE: In production, restrict the application DB role to INSERT + SELECT only
-- on audit_logs (REVOKE UPDATE, DELETE) and/or attach a BEFORE UPDATE/DELETE trigger raising an exception.
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID REFERENCES trust_cases(id) ON DELETE SET NULL,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,                         -- e.g., 'vault.created', 'signer.verified', 'schedule.exported'
    ip_hash TEXT,                                 -- Salted SHA-256 hash (privacy-preserving)
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,  -- Never contains keys, mnemonics, or plaintext hints
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_logs_firm_time ON audit_logs (firm_id, created_at DESC);
CREATE INDEX idx_audit_logs_case_time ON audit_logs (trust_case_id, created_at DESC);
```

---

## 7. Phased Build Plan & `#buildInPublic` Milestones (~4–5 Weeks Solo)

Feed these phases into **Antigravity** one milestone at a time. Each phase produces both shippable code and a crisp technical `#buildInPublic` post.

### Phase 1: Foundation, Go API & Zero-Custody Guardrails (Days 1–4)
- [ ] Initialize monorepo: `apps/api` (Go 1.23+, `chi`, `pgx/v5`, `sqlc`, `golang-migrate`), `apps/web` (React + Vite + TypeScript + Tailwind), `api/openapi.yaml`, `docker-compose.yml` (PostgreSQL 16).
- [ ] Apply the 11-table PostgreSQL migration and generate compile-time type-safe queries with `sqlc`.
- [ ] Implement Auth & Multi-Tenant RBAC middleware enforcing `firm_id` scoping on **every** query (plus a Local Dev Auth adapter for instant Sandbox Demo mode).
- [ ] Build `internal/guardrails/secret_scanner.go` middleware rejecting BIP-39 mnemonics, 64-hex private keys (with field allowlist for hashes), and `xprv` strings — backed by table-driven `go test` cases.
- [ ] Build white-label Attorney Portal shell UI (firm logo, CSS variable accent theming, Trust Cases table, Sandbox Mode toggle).
- **📢 `#buildInPublic` Post #1:** *"Why I'm building a zero-custody crypto estate portal in Go — and how HTTP middleware actively blocks seed phrases and private keys before they ever reach Postgres."*

### Phase 2: Trust Case Lifecycle & Zero-Knowledge Location Hints (Days 5–9)
- [ ] Implement Trust Case CRUD & status state machine (`draft → onboarding → vault_pending → active → check_in_due → triggered → archived`) with `key_topology` selection (defaulting to **Model A: Grantor-Majority `2-of-3`**).
- [ ] Add magic-link `case_invitations` flow (SHA-256 hashed tokens, expiration, single-use acceptance) for Client, Successor Trustee, and optional Advisor.
- [ ] Build Client Intake Portal for `asset_inventory` (exchange accounts & standalone wallets — never credentials).
- [ ] Implement browser-side **Web Crypto API (`AES-256-GCM` + `PBKDF2-SHA256`)** helper so physical storage location hints and sensitive notes are encrypted client-side before upload; add an expandable **"Inspect Server Payload"** toggle in Sandbox Mode proving the Go API only ever sees ciphertext.
- **📢 `#buildInPublic` Post #2:** *"The '$5 wrench attack' problem in crypto estate SaaS — encrypting physical hardware-wallet locations in the browser with Web Crypto AES-256-GCM so even a full DB breach leaks zero locations."*

### Phase 3: Non-Custodial Safe Vaults & Cryptographic Signer Proofs (Days 10–15)
- [ ] Integrate `wagmi` + `viem` + `@safe-global/protocol-kit` on **Base Sepolia** first.
- [ ] Build Go **EIP-191 / SIWE challenge + verification** endpoints using `go-ethereum/crypto` + `accounts.TextHash` (`SigToPub` / `ecrecover`) so every signer cryptographically proves control of their public address before vault deployment.
- [ ] Build a 3-step guided wizard to deploy a **Grantor-Majority `2-of-3` Safe** (Grantor Daily + Grantor Estate Backup + Successor Trustee) and record the Safe address, version, signer proofs, and `deployment_tx_hash`.
- [ ] Add a Go **read-only balance reader** (`go-ethereum/ethclient`) displaying live ETH & ERC-20 balances inside the Trust Case dashboard (with clean error isolation & caching).
- **📢 `#buildInPublic` Post #3:** *"Why attorneys shouldn't hold client keys — designing Grantor-Majority 2-of-3 Safe vaults and verifying every signer server-side in Go with EIP-191 `ecrecover`."*

### Phase 4: Automated Legal Exhibits & Sovereign Recovery Escape Hatch (Days 16–20)
- [ ] Create HTML/CSS print templates rendered server-side (`chromedp` or Gotenberg) for:
  1. **Exhibit A — Digital Asset Schedule** (trust metadata, `key_topology`, Safe contract address, chain ID, signer public addresses, and non-vault `asset_inventory`).
  2. **Confidential Letter of Instruction** (plain-English recovery playbook for the successor trustee, with placeholder block for offline passphrase / printed hint sheet).
  3. **Sovereign Recovery Kit** (step-by-step zero-lock-in guide to recover funds directly on `app.safe.global` if this platform disappears).
- [ ] Compute `crypto/sha256` fingerprint in Go, upload versioned PDFs (local adapter in dev, GCS in prod), persist in `documents`, and expose an integrity-verification check.
- [ ] Display prominent UPL disclaimer banner across UI and generated PDF footers: *"Draft software workflow output only. Not legal, tax, or investment advice. Review with licensed counsel."*
- **📢 `#buildInPublic` Post #4:** *"Designing for the 30-year startup extinction problem — every generated Letter of Instruction embeds a Sovereign Recovery Kit pointing directly to `app.safe.global` with SHA-256 tamper evidence."*

### Phase 5: Annual Check-Ins, Billing & Flagship Launch (Days 21–25)
- [ ] Build the `check_ins` scheduling & reminder job (annual proof-of-life & signed EIP-191 hardware-wallet readiness verification).
- [ ] Wire up append-only audit log export (CSV / JSON) so attorneys can archive verifiable onboarding & check-in records in client files.
- [ ] Integrate **Stripe Go SDK** billing — **Pay-As-You-Go** (`$0/mo + $249` per active trust case) or **Firm Pro** (`$99/mo + $149` per active trust case) — behind a feature flag for beta pilots.
- [ ] Package Go API in a distroless Docker image, deploy to Google Cloud Run (with public no-login **Sandbox Demo Mode**), and run an end-to-end walkthrough.
- **📢 `#buildInPublic` Post #5:** *"Shipping Crypto Trust v1: full walkthrough, architecture diagram, ADRs, and a live zero-custody Sandbox Demo you can test right from your browser."*

### Phase 6: Post-MVP Roadmap (Differentiation)
- **Bitcoin Native Support (`chain_family = 'bitcoin'`):** `2-of-3` P2WSH / Taproot output descriptors & PSBT coordination (reusing the existing `vaults.descriptor` column).
- **Model C — Time-Delayed Recovery:** On-chain Safe Delay / Recovery module (or BTC Miniscript/Liana) enforcing a 30–90 day Grantor veto window.
- **Safe Passkeys (WebAuthn / EIP-7212):** FaceID/TouchID onboarding for non-technical spouses / successor trustees with optional sponsored deployment gas.
- **Institutional Key-Agent Integrations:** Optional opt-in third-party cosigner APIs for firms wanting Model B collaborative custody.

---

## 8. Flagship Portfolio & Engineering Showcase Checklist (`marceltawamba.github.io`)

To make this project stand out as a flagship systems-engineering piece on [`marceltawamba.github.io`](https://marceltawamba.github.io/):

- [ ] **Live No-Login Sandbox Demo Mode:** Pre-seeded firm ("Apex Estate Counsel — Demo"), sample Trust Case, interactive **Web Crypto Encryption Inspector** (showing plaintext → browser AES-256-GCM ciphertext → what the Go server actually stores), simulated secret-phrase rejection demo, and downloadable sample SHA-256-hashed PDF exhibits.
- [ ] **Architecture Decision Records (`docs/adr/`):**
  - `001-go-chi-sqlc-backend.md` — Why Go + `chi` + `pgx/v5` + `sqlc` over Node/Fastify for a security-sensitive financial workflow API.
  - `002-safe-over-custom-solidity.md` — Why reusing battle-tested Safe smart accounts beats writing custom estate contracts in MVP.
  - `003-grantor-majority-key-topology.md` — Solving attorney malpractice refusal and live collusion in `2-of-3` setups.
  - `004-client-side-web-crypto-hints.md` — Defending against physical-location data breaches with zero-knowledge browser encryption.
  - `005-chain-family-aware-schema.md` — Keeping Phase 1 EVM-focused while preparing the schema for Bitcoin descriptors/PSBT.
- [ ] **Automated Security Invariant Test Suite (`go test ./...` + Vitest):**
  - Cross-tenant isolation tests (Firm A cannot read/mutate Firm B's cases, vaults, documents, or audit logs).
  - Secret-scanner rejection tests (12/24-word BIP-39 phrases, 64-hex private keys, `xprv`/`tprv` strings rejected with `422` and zero echo in logs; allowlisted `tx_hash` & `sha256_hash` pass).
  - EIP-191 `ecrecover` proof tests (wrong signer, expired nonce, replayed nonce, mutated payload all fail closed).
  - Server-blind ciphertext test (confirming API never accepts plaintext `location_hint` keys and stores only valid envelope fields).
  - SHA-256 PDF integrity test (verifying stored hash matches generated PDF bytes).
- [ ] **Clean Portfolio Write-Up:** Short problem statement, architecture diagram, key trade-offs table, live Sandbox link, GitHub repo link, and screenshots across desktop viewports.

---

## 9. Legal & Compliance Guardrails (Keep It Pure Software)

1. **Unauthorized Practice of Law (UPL) Mitigation:**
   - Never sell standalone trust instruments directly to consumers.
   - Generate *draft exhibits and recovery schedules* that licensed attorneys review, edit, and attach to their own executed Trust Agreements.
2. **Non-Custodial Safe Harbor:**
   - Platform never generates, transmits, or stores private keys, BIP-39 seed phrases, or unencrypted extended private keys.
   - Under default Model A (`grantor_majority_2_of_3`), both the platform **and** the law firm hold **0 signing keys**.
3. **Zero-Knowledge Privacy Posture:**
   - Physical wallet storage locations and sensitive account notes are encrypted client-side before leaving the browser; the platform cannot decrypt them even under subpoena or full database compromise.
4. **Terms of Service & B2B DPA:**
   - Explicitly frame the platform as a B2B SaaS workflow provider operating under the firm's direction, with no fiduciary, custodial, legal, or tax advisory relationship.

---

## 10. Ready-to-Paste Phase 1 Kickoff Prompt for Antigravity

```text
Read crypto-trust-b2b2c-antigravity-spec.md (v2 — Go + React/TS).

Let's execute Phase 1 (Foundation, Go API & Zero-Custody Guardrails):
1. Scaffold a clean monorepo:
   - apps/api: Go 1.23+ using chi, pgx/v5, sqlc, golang-migrate, and go-ethereum (stdlib crypto/sha256 + slog).
   - apps/web: React + Vite + TypeScript + Tailwind CSS.
   - api/openapi.yaml: Initial OpenAPI 3.1 contract for firms, trust cases, and health endpoints.
   - docker-compose.yml: Local PostgreSQL 16.
2. Create the SQL migration matching Section 6 (all 11 tables, constraints, and indexes) and configure sqlc.
3. Implement:
   - Multi-tenant RBAC middleware enforcing firm_id scoping on every query (with a Local Dev Auth adapter for Sandbox Demo mode).
   - internal/guardrails/secret_scanner.go middleware rejecting BIP-39 mnemonics, 64-hex private keys (allowlisting deployment_tx_hash and sha256_hash), and xprv/yprv/zprv/tprv strings with 422 and zero payload logging.
   - Comprehensive table-driven `go test ./...` tests covering the secret scanner and tenant isolation basics.
4. Build a clean, modern white-label Attorney Portal dashboard shell in apps/web with a Sandbox Demo toggle and seeded mock/dev firm data so I can preview the UX right away.
5. Confirm zero private keys, seed phrases, or plaintext physical location hints are modeled anywhere in SQL, Go structs, or TypeScript types.
```
