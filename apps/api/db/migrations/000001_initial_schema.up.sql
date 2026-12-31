-- Crypto Trust B2B2C — Initial 11-Table Schema (Zero-Custody)
-- None of the tables below model private keys, BIP-39 mnemonics, xprivs,
-- or plaintext physical location hints.

CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- 1. Law Firms / RIAs / CPAs (B2B Tenants)
CREATE TABLE firms (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug TEXT UNIQUE NOT NULL,
    brand_primary_color TEXT NOT NULL DEFAULT '#1E293B',
    logo_url TEXT,
    jurisdiction_state TEXT,
    subscription_status TEXT NOT NULL DEFAULT 'trialing'
        CHECK (subscription_status IN ('trialing', 'active', 'past_due', 'canceled')),
    stripe_customer_id TEXT UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- 2. Global User Identities (Decoupled from a single firm)
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    external_auth_id TEXT UNIQUE NOT NULL,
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
    trust_name TEXT NOT NULL,
    governing_state TEXT NOT NULL,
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

-- 5. Magic-Link Case Invitations
CREATE TABLE case_invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    invited_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    email TEXT NOT NULL,
    role TEXT NOT NULL CHECK (role IN ('client', 'successor', 'advisor')),
    token_hash TEXT UNIQUE NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_case_invitations_case ON case_invitations (trust_case_id);

-- 6. Non-Vault Asset Inventory (Feeds Exhibit A)
CREATE TABLE asset_inventory (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    asset_category TEXT NOT NULL
        CHECK (asset_category IN ('exchange_account', 'hardware_wallet', 'software_wallet', 'other')),
    institution_or_label TEXT NOT NULL,
    public_identifier TEXT,
    network_hint TEXT,
    encrypted_notes JSONB,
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
    chain_id INTEGER,
    vault_address TEXT NOT NULL,
    descriptor TEXT,
    safe_version TEXT,
    deployment_tx_hash TEXT,
    threshold INTEGER NOT NULL DEFAULT 2 CHECK (threshold >= 1),
    signer_count INTEGER NOT NULL DEFAULT 3 CHECK (signer_count >= threshold),
    is_verified BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (chain_family, chain_id, vault_address)
);
CREATE INDEX idx_vaults_case ON vaults (trust_case_id);

-- 8. Vault Signers (Role Mapping, Encrypted Hints & EIP-191 Proofs)
CREATE TABLE vault_signers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    vault_id UUID NOT NULL REFERENCES vaults(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    signer_role TEXT NOT NULL
        CHECK (signer_role IN ('grantor_primary', 'grantor_backup', 'successor_trustee', 'backup_advisor')),
    signer_type TEXT NOT NULL DEFAULT 'hardware_wallet'
        CHECK (signer_type IN ('hardware_wallet', 'passkey', 'eoa')),
    wallet_address TEXT NOT NULL,
    hardware_label TEXT,
    encrypted_location_hint JSONB,
    verification_nonce TEXT,
    verification_expires_at TIMESTAMPTZ,
    verification_signature TEXT,
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (vault_id, wallet_address)
);
CREATE INDEX idx_vault_signers_vault ON vault_signers (vault_id);

-- 9. Generated Legal Schedules & Recovery Documents (SHA-256 Fingerprinted)
CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    doc_type TEXT NOT NULL
        CHECK (doc_type IN ('digital_asset_schedule', 'letter_of_instruction', 'sovereign_recovery_kit')),
    storage_path TEXT NOT NULL,
    sha256_hash TEXT NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    generated_by_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (trust_case_id, doc_type, version)
);
CREATE INDEX idx_documents_case ON documents (trust_case_id);

-- 10. Annual Hardware-Wallet Check-Ins
CREATE TABLE check_ins (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID NOT NULL REFERENCES trust_cases(id) ON DELETE CASCADE,
    vault_signer_id UUID NOT NULL REFERENCES vault_signers(id) ON DELETE CASCADE,
    due_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ,
    verification_nonce TEXT,
    verification_signature TEXT,
    status TEXT NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'completed', 'overdue', 'skipped')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_check_ins_due ON check_ins (status, due_at);

-- 11. Append-Only Immutable Audit Log
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    firm_id UUID NOT NULL REFERENCES firms(id) ON DELETE CASCADE,
    trust_case_id UUID REFERENCES trust_cases(id) ON DELETE SET NULL,
    actor_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action TEXT NOT NULL,
    ip_hash TEXT,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_audit_logs_firm_time ON audit_logs (firm_id, created_at DESC);
CREATE INDEX idx_audit_logs_case_time ON audit_logs (trust_case_id, created_at DESC);

CREATE OR REPLACE FUNCTION prevent_audit_log_mutation()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'audit_logs is append-only: % is forbidden', TG_OP;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_audit_logs_immutable
    BEFORE UPDATE OR DELETE ON audit_logs
    FOR EACH ROW
    EXECUTE FUNCTION prevent_audit_log_mutation();
