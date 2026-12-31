-- name: ListFirms :many
SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, created_at, updated_at
FROM firms
ORDER BY name ASC;

-- name: GetFirmByID :one
SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, created_at, updated_at
FROM firms
WHERE id = $1;

-- name: GetFirmBySlug :one
SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, created_at, updated_at
FROM firms
WHERE slug = $1;

-- name: ListTrustCasesByFirm :many
SELECT id, firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status, created_at, updated_at
FROM trust_cases
WHERE firm_id = $1
ORDER BY updated_at DESC;

-- name: GetTrustCaseByID :one
SELECT id, firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status, created_at, updated_at
FROM trust_cases
WHERE firm_id = $1 AND id = $2;

-- name: CreateTrustCase :one
INSERT INTO trust_cases (firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status, created_at, updated_at;

-- name: ListVaultsByCase :many
SELECT id, firm_id, trust_case_id, chain_family, chain_id, vault_address, descriptor, safe_version, deployment_tx_hash, threshold, signer_count, is_verified, created_at, updated_at
FROM vaults
WHERE firm_id = $1 AND trust_case_id = $2
ORDER BY created_at ASC;

-- name: ListVaultSignersByCase :many
SELECT vs.id, vs.firm_id, vs.vault_id, vs.user_id, vs.signer_role, vs.signer_type, vs.wallet_address, vs.hardware_label, vs.encrypted_location_hint, vs.verification_nonce, vs.verification_expires_at, vs.verification_signature, vs.verified_at, vs.created_at
FROM vault_signers vs
JOIN vaults v ON v.id = vs.vault_id AND v.firm_id = $1
WHERE vs.firm_id = $1 AND v.trust_case_id = $2
ORDER BY vs.created_at ASC;

-- name: ListAssetInventoryByCase :many
SELECT id, firm_id, trust_case_id, asset_category, institution_or_label, public_identifier, network_hint, encrypted_notes, created_at, updated_at
FROM asset_inventory
WHERE firm_id = $1 AND trust_case_id = $2
ORDER BY created_at ASC;

-- name: ListDocumentsByCase :many
SELECT id, firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id, generated_at
FROM documents
WHERE firm_id = $1 AND trust_case_id = $2
ORDER BY doc_type ASC, version DESC;

-- name: ListCheckInsByCase :many
SELECT id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at
FROM check_ins
WHERE firm_id = $1 AND trust_case_id = $2
ORDER BY due_at ASC;

-- name: ListAuditLogsByFirm :many
SELECT id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at
FROM audit_logs
WHERE firm_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: ListAuditLogsByCase :many
SELECT id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at
FROM audit_logs
WHERE firm_id = $1 AND trust_case_id = $2
ORDER BY created_at DESC;

-- name: AppendAuditLog :one
INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at;
