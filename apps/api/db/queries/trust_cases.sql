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

-- name: UpdateTrustCaseStatus :one
UPDATE trust_cases
SET status = $3, updated_at = now()
WHERE firm_id = $1 AND id = $2
RETURNING id, firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status, created_at, updated_at;

-- name: ListInvitationsByCase :many
SELECT id, firm_id, trust_case_id, invited_by_user_id, email, role, expires_at, accepted_at, created_at
FROM case_invitations
WHERE firm_id = $1 AND trust_case_id = $2
ORDER BY created_at DESC;

-- name: CreateCaseInvitation :one
INSERT INTO case_invitations (firm_id, trust_case_id, invited_by_user_id, email, role, token_hash, expires_at)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, firm_id, trust_case_id, invited_by_user_id, email, role, expires_at, accepted_at, created_at;

-- name: GetInvitationPreviewByTokenHash :one
SELECT
    f.name AS firm_name,
    f.slug AS firm_slug,
    f.brand_primary_color,
    tc.trust_name,
    tc.governing_state,
    ci.role,
    ci.email,
    ci.expires_at,
    ci.accepted_at
FROM case_invitations ci
JOIN firms f ON f.id = ci.firm_id
JOIN trust_cases tc ON tc.id = ci.trust_case_id AND tc.firm_id = ci.firm_id
WHERE ci.token_hash = $1;

-- name: MarkInvitationAccepted :one
UPDATE case_invitations
SET accepted_at = now()
WHERE id = $1 AND accepted_at IS NULL
RETURNING id, firm_id, trust_case_id, invited_by_user_id, email, role, expires_at, accepted_at, created_at;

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

-- name: UpdateSignerEncryptedHint :one
UPDATE vault_signers vs
SET encrypted_location_hint = $4
FROM vaults v
WHERE vs.vault_id = v.id
  AND v.firm_id = $1
  AND v.trust_case_id = $2
  AND vs.firm_id = $1
  AND vs.id = $3
RETURNING vs.id, vs.firm_id, vs.vault_id, vs.user_id, vs.signer_role, vs.signer_type, vs.wallet_address, vs.hardware_label, vs.encrypted_location_hint, vs.verification_signature, vs.verified_at, vs.created_at;

-- name: ListAssetInventoryByCase :many
SELECT id, firm_id, trust_case_id, asset_category, institution_or_label, public_identifier, network_hint, encrypted_notes, created_at, updated_at
FROM asset_inventory
WHERE firm_id = $1 AND trust_case_id = $2
ORDER BY created_at ASC;

-- name: CreateAssetInventory :one
INSERT INTO asset_inventory (firm_id, trust_case_id, asset_category, institution_or_label, public_identifier, network_hint, encrypted_notes)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, firm_id, trust_case_id, asset_category, institution_or_label, public_identifier, network_hint, encrypted_notes, created_at, updated_at;

-- name: DeleteAssetInventory :execrows
DELETE FROM asset_inventory
WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3;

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

-- name: GetVaultByID :one
SELECT id, firm_id, trust_case_id, chain_family, chain_id, vault_address, descriptor, safe_version, deployment_tx_hash, threshold, signer_count, is_verified, created_at, updated_at
FROM vaults
WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3;

-- name: CreatePendingVault :one
INSERT INTO vaults (firm_id, trust_case_id, chain_family, chain_id, vault_address, safe_version, threshold, signer_count, is_verified)
VALUES ($1, $2, 'evm', $3, $4, '1.4.1', 2, 3, false)
RETURNING id, firm_id, trust_case_id, chain_family, chain_id, vault_address, descriptor, safe_version, deployment_tx_hash, threshold, signer_count, is_verified, created_at, updated_at;

-- name: FinalizeVaultDeployment :one
UPDATE vaults
SET chain_id = $3, vault_address = $4, safe_version = $5, deployment_tx_hash = $6, threshold = $7, is_verified = true, updated_at = now()
WHERE firm_id = $1 AND trust_case_id = $2
RETURNING id, firm_id, trust_case_id, chain_family, chain_id, vault_address, descriptor, safe_version, deployment_tx_hash, threshold, signer_count, is_verified, created_at, updated_at;

-- name: SetSignerChallenge :one
UPDATE vault_signers
SET wallet_address = $3, signer_type = $4, hardware_label = $5, verification_nonce = $6, verification_expires_at = $7,
    verified_at = CASE WHEN lower(wallet_address) = lower($3) THEN verified_at ELSE NULL END
WHERE firm_id = $1 AND id = $2
RETURNING id, firm_id, vault_id, user_id, signer_role, signer_type, wallet_address, hardware_label, encrypted_location_hint, verification_nonce, verification_expires_at, verification_signature, verified_at, created_at;

-- name: MarkSignerVerified :one
UPDATE vault_signers
SET verification_signature = $3, verified_at = now(), verification_nonce = NULL, verification_expires_at = NULL
WHERE firm_id = $1 AND id = $2
RETURNING id, firm_id, vault_id, user_id, signer_role, signer_type, wallet_address, hardware_label, encrypted_location_hint, verification_signature, verified_at, created_at;

-- name: GetDocumentByID :one
SELECT id, firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id, generated_at
FROM documents
WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3;

-- name: CreateDocument :one
INSERT INTO documents (firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id)
VALUES (
    $1, $2, $3, $4, $5,
    COALESCE((SELECT MAX(version) FROM documents WHERE firm_id = $1 AND trust_case_id = $2 AND doc_type = $3), 0) + 1,
    $6
)
RETURNING id, firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id, generated_at;

-- name: AppendAuditLog :one
INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at;

-- name: CreateCheckIn :one
INSERT INTO check_ins (firm_id, trust_case_id, vault_signer_id, due_at, status)
VALUES ($1, $2, $3, $4, 'pending')
RETURNING id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at;

-- name: CompleteCheckIn :one
UPDATE check_ins
SET status = 'completed', completed_at = $4, verification_signature = $5, verification_nonce = NULL
WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
RETURNING id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at;

-- name: UpdateFirmBilling :one
UPDATE firms
SET subscription_status = COALESCE(NULLIF($2, ''), subscription_status),
    stripe_customer_id = COALESCE(NULLIF($3, ''), stripe_customer_id),
    updated_at = now()
WHERE id = $1
RETURNING id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, stripe_customer_id, created_at, updated_at;
