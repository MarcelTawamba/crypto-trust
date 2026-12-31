package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

// PostgresStore backs the Store interface using PostgreSQL via pgxpool.
// Every firm-owned query includes an explicit WHERE firm_id = $1 clause.
type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) Mode() string { return "postgres" }

func (s *PostgresStore) ListFirms(ctx context.Context) ([]domain.Firm, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, created_at, updated_at
		FROM firms
		ORDER BY name ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Firm, 0)
	for rows.Next() {
		var f domain.Firm
		if err := rows.Scan(
			&f.ID, &f.Name, &f.Slug, &f.BrandPrimaryColor,
			&f.LogoURL, &f.JurisdictionState, &f.SubscriptionStatus,
			&f.CreatedAt, &f.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

func (s *PostgresStore) GetFirmByID(ctx context.Context, firmID uuid.UUID) (domain.Firm, error) {
	var f domain.Firm
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, created_at, updated_at
		FROM firms
		WHERE id = $1
	`, firmID).Scan(
		&f.ID, &f.Name, &f.Slug, &f.BrandPrimaryColor,
		&f.LogoURL, &f.JurisdictionState, &f.SubscriptionStatus,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Firm{}, ErrNotFound
	}
	return f, err
}

func (s *PostgresStore) GetFirmBySlug(ctx context.Context, slug string) (domain.Firm, error) {
	var f domain.Firm
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, created_at, updated_at
		FROM firms
		WHERE slug = $1
	`, slug).Scan(
		&f.ID, &f.Name, &f.Slug, &f.BrandPrimaryColor,
		&f.LogoURL, &f.JurisdictionState, &f.SubscriptionStatus,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Firm{}, ErrNotFound
	}
	return f, err
}

func (s *PostgresStore) ListTrustCases(ctx context.Context, firmID uuid.UUID) ([]domain.TrustCase, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT
			tc.id, tc.firm_id, tc.client_id, tc.attorney_id,
			tc.trust_name, tc.governing_state, tc.key_topology, tc.status,
			COALESCE((SELECT MAX(v.signer_count) FROM vaults v WHERE v.firm_id = $1 AND v.trust_case_id = tc.id), 3),
			COALESCE((SELECT COUNT(*) FROM vault_signers vs JOIN vaults v ON v.id = vs.vault_id AND v.firm_id = $1 WHERE vs.firm_id = $1 AND v.trust_case_id = tc.id AND vs.verified_at IS NOT NULL), 0),
			(SELECT v.vault_address FROM vaults v WHERE v.firm_id = $1 AND v.trust_case_id = tc.id ORDER BY v.created_at ASC LIMIT 1),
			(SELECT v.chain_id FROM vaults v WHERE v.firm_id = $1 AND v.trust_case_id = tc.id ORDER BY v.created_at ASC LIMIT 1),
			(SELECT ci.due_at FROM check_ins ci WHERE ci.firm_id = $1 AND ci.trust_case_id = tc.id AND ci.status = 'pending' ORDER BY ci.due_at ASC LIMIT 1),
			tc.created_at, tc.updated_at
		FROM trust_cases tc
		WHERE tc.firm_id = $1
		ORDER BY tc.updated_at DESC
	`, firmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.TrustCase, 0)
	for rows.Next() {
		var tc domain.TrustCase
		if err := rows.Scan(
			&tc.ID, &tc.FirmID, &tc.ClientID, &tc.AttorneyID,
			&tc.TrustName, &tc.GoverningState, &tc.KeyTopology, &tc.Status,
			&tc.SignerCount, &tc.VerifiedSigners, &tc.VaultAddress, &tc.ChainID, &tc.NextCheckInAt,
			&tc.CreatedAt, &tc.UpdatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, tc)
	}
	return out, rows.Err()
}

func (s *PostgresStore) GetTrustCaseDetail(ctx context.Context, firmID, caseID uuid.UUID) (domain.TrustCaseDetail, error) {
	var tc domain.TrustCase
	err := s.pool.QueryRow(ctx, `
		SELECT id, firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status, created_at, updated_at
		FROM trust_cases
		WHERE firm_id = $1 AND id = $2
	`, firmID, caseID).Scan(
		&tc.ID, &tc.FirmID, &tc.ClientID, &tc.AttorneyID,
		&tc.TrustName, &tc.GoverningState, &tc.KeyTopology, &tc.Status,
		&tc.CreatedAt, &tc.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.TrustCaseDetail{}, ErrNotFound
	}
	if err != nil {
		return domain.TrustCaseDetail{}, err
	}

	detail := domain.TrustCaseDetail{
		TrustCase:      tc,
		Vaults:         []domain.Vault{},
		Signers:        []domain.VaultSigner{},
		AssetInventory: []domain.AssetInventoryItem{},
		Documents:      []domain.Document{},
		CheckIns:       []domain.CheckIn{},
		AuditLogs:      []domain.AuditLog{},
	}

	if vRows, err := s.pool.Query(ctx, `
		SELECT id, firm_id, trust_case_id, chain_family, chain_id, vault_address, descriptor, safe_version, deployment_tx_hash, threshold, signer_count, is_verified, created_at, updated_at
		FROM vaults WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY created_at ASC
	`, firmID, caseID); err == nil {
		defer vRows.Close()
		for vRows.Next() {
			var v domain.Vault
			if err := vRows.Scan(&v.ID, &v.FirmID, &v.TrustCaseID, &v.ChainFamily, &v.ChainID, &v.VaultAddress, &v.Descriptor, &v.SafeVersion, &v.DeploymentTxHash, &v.Threshold, &v.SignerCount, &v.IsVerified, &v.CreatedAt, &v.UpdatedAt); err != nil {
				return domain.TrustCaseDetail{}, err
			}
			detail.Vaults = append(detail.Vaults, v)
		}
	} else {
		return domain.TrustCaseDetail{}, err
	}

	if sRows, err := s.pool.Query(ctx, `
		SELECT vs.id, vs.firm_id, vs.vault_id, vs.user_id, vs.signer_role, vs.signer_type, vs.wallet_address, vs.hardware_label, vs.encrypted_location_hint, vs.verification_signature, vs.verified_at, vs.created_at
		FROM vault_signers vs
		JOIN vaults v ON v.id = vs.vault_id AND v.firm_id = $1
		WHERE vs.firm_id = $1 AND v.trust_case_id = $2
		ORDER BY vs.created_at ASC
	`, firmID, caseID); err == nil {
		defer sRows.Close()
		for sRows.Next() {
			var sg domain.VaultSigner
			var envBytes []byte
			if err := sRows.Scan(&sg.ID, &sg.FirmID, &sg.VaultID, &sg.UserID, &sg.SignerRole, &sg.SignerType, &sg.WalletAddress, &sg.HardwareLabel, &envBytes, &sg.VerificationSignature, &sg.VerifiedAt, &sg.CreatedAt); err != nil {
				return domain.TrustCaseDetail{}, err
			}
			if len(envBytes) > 0 && string(envBytes) != "null" {
				var env domain.EncryptedEnvelope
				if err := json.Unmarshal(envBytes, &env); err == nil {
					sg.EncryptedLocationHint = &env
				}
			}
			detail.Signers = append(detail.Signers, sg)
		}
	} else {
		return domain.TrustCaseDetail{}, err
	}

	if aRows, err := s.pool.Query(ctx, `
		SELECT id, firm_id, trust_case_id, asset_category, institution_or_label, public_identifier, network_hint, encrypted_notes, created_at, updated_at
		FROM asset_inventory WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY created_at ASC
	`, firmID, caseID); err == nil {
		defer aRows.Close()
		for aRows.Next() {
			var ai domain.AssetInventoryItem
			var envBytes []byte
			if err := aRows.Scan(&ai.ID, &ai.FirmID, &ai.TrustCaseID, &ai.AssetCategory, &ai.InstitutionOrLabel, &ai.PublicIdentifier, &ai.NetworkHint, &envBytes, &ai.CreatedAt, &ai.UpdatedAt); err != nil {
				return domain.TrustCaseDetail{}, err
			}
			if len(envBytes) > 0 && string(envBytes) != "null" {
				var env domain.EncryptedEnvelope
				if err := json.Unmarshal(envBytes, &env); err == nil {
					ai.EncryptedNotes = &env
				}
			}
			detail.AssetInventory = append(detail.AssetInventory, ai)
		}
	} else {
		return domain.TrustCaseDetail{}, err
	}

	if dRows, err := s.pool.Query(ctx, `
		SELECT id, firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id, generated_at
		FROM documents WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY doc_type ASC, version DESC
	`, firmID, caseID); err == nil {
		defer dRows.Close()
		for dRows.Next() {
			var d domain.Document
			if err := dRows.Scan(&d.ID, &d.FirmID, &d.TrustCaseID, &d.DocType, &d.StoragePath, &d.SHA256Hash, &d.Version, &d.GeneratedByUserID, &d.GeneratedAt); err != nil {
				return domain.TrustCaseDetail{}, err
			}
			detail.Documents = append(detail.Documents, d)
		}
	} else {
		return domain.TrustCaseDetail{}, err
	}

	if cRows, err := s.pool.Query(ctx, `
		SELECT id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at
		FROM check_ins WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY due_at ASC
	`, firmID, caseID); err == nil {
		defer cRows.Close()
		for cRows.Next() {
			var c domain.CheckIn
			if err := cRows.Scan(&c.ID, &c.FirmID, &c.TrustCaseID, &c.VaultSignerID, &c.DueAt, &c.CompletedAt, &c.VerificationSignature, &c.Status, &c.CreatedAt); err != nil {
				return domain.TrustCaseDetail{}, err
			}
			detail.CheckIns = append(detail.CheckIns, c)
		}
	} else {
		return domain.TrustCaseDetail{}, err
	}

	if lRows, err := s.pool.Query(ctx, `
		SELECT id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at
		FROM audit_logs WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY created_at DESC
	`, firmID, caseID); err == nil {
		defer lRows.Close()
		for lRows.Next() {
			var l domain.AuditLog
			var metaBytes []byte
			if err := lRows.Scan(&l.ID, &l.FirmID, &l.TrustCaseID, &l.ActorUserID, &l.Action, &l.IPHash, &metaBytes, &l.CreatedAt); err != nil {
				return domain.TrustCaseDetail{}, err
			}
			l.Metadata = map[string]any{}
			if len(metaBytes) > 0 {
				_ = json.Unmarshal(metaBytes, &l.Metadata)
			}
			detail.AuditLogs = append(detail.AuditLogs, l)
		}
	} else {
		return domain.TrustCaseDetail{}, err
	}

	detail.TrustCase.SignerCount = len(detail.Signers)
	if detail.TrustCase.SignerCount == 0 && len(detail.Vaults) > 0 {
		detail.TrustCase.SignerCount = detail.Vaults[0].SignerCount
	}
	verified := 0
	for _, sg := range detail.Signers {
		if sg.VerifiedAt != nil {
			verified++
		}
	}
	detail.TrustCase.VerifiedSigners = verified
	if len(detail.Vaults) > 0 {
		addr := detail.Vaults[0].VaultAddress
		detail.TrustCase.VaultAddress = &addr
		detail.TrustCase.ChainID = detail.Vaults[0].ChainID
	}

	return detail, nil
}

func (s *PostgresStore) CreateTrustCase(ctx context.Context, firmID, actorUserID uuid.UUID, input domain.CreateTrustCaseInput) (domain.TrustCase, error) {
	topology := input.KeyTopology
	if topology == "" {
		topology = domain.TopologyGrantorMajority
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.TrustCase{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var tc domain.TrustCase
	err = tx.QueryRow(ctx, `
		INSERT INTO trust_cases (firm_id, attorney_id, trust_name, governing_state, key_topology, status)
		VALUES ($1, $2, $3, $4, $5, 'draft')
		RETURNING id, firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status, created_at, updated_at
	`, firmID, actorUserID, strings.TrimSpace(input.TrustName), strings.ToUpper(strings.TrimSpace(input.GoverningState)), topology).Scan(
		&tc.ID, &tc.FirmID, &tc.ClientID, &tc.AttorneyID,
		&tc.TrustName, &tc.GoverningState, &tc.KeyTopology, &tc.Status,
		&tc.CreatedAt, &tc.UpdatedAt,
	)
	if err != nil {
		return domain.TrustCase{}, err
	}

	meta, _ := json.Marshal(map[string]any{
		"governing_state":    tc.GoverningState,
		"key_topology":       tc.KeyTopology,
		"platform_keys_held": 0,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'trust_case.created', $4)
	`, firmID, tc.ID, actorUserID, meta); err != nil {
		return domain.TrustCase{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.TrustCase{}, err
	}
	tc.SignerCount = 3
	return tc, nil
}

func (s *PostgresStore) ListAuditLogs(ctx context.Context, firmID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at
		FROM audit_logs
		WHERE firm_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, firmID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.AuditLog, 0)
	for rows.Next() {
		var l domain.AuditLog
		var metaBytes []byte
		if err := rows.Scan(&l.ID, &l.FirmID, &l.TrustCaseID, &l.ActorUserID, &l.Action, &l.IPHash, &metaBytes, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.Metadata = map[string]any{}
		if len(metaBytes) > 0 {
			_ = json.Unmarshal(metaBytes, &l.Metadata)
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func (s *PostgresStore) AppendAuditLog(ctx context.Context, entry domain.AuditLog) (domain.AuditLog, error) {
	if entry.Metadata == nil {
		entry.Metadata = map[string]any{}
	}
	metaBytes, err := json.Marshal(entry.Metadata)
	if err != nil {
		return domain.AuditLog{}, err
	}
	var out domain.AuditLog
	var returnedMeta []byte
	created := entry.CreatedAt
	if created.IsZero() {
		created = time.Now().UTC()
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at
	`, entry.FirmID, entry.TrustCaseID, entry.ActorUserID, entry.Action, entry.IPHash, metaBytes, created).Scan(
		&out.ID, &out.FirmID, &out.TrustCaseID, &out.ActorUserID, &out.Action, &out.IPHash, &returnedMeta, &out.CreatedAt,
	)
	if err != nil {
		return domain.AuditLog{}, err
	}
	out.Metadata = map[string]any{}
	if len(returnedMeta) > 0 {
		_ = json.Unmarshal(returnedMeta, &out.Metadata)
	}
	return out, nil
}
