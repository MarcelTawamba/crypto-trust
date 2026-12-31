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
	"github.com/marceltawamba/crypto-trust/apps/api/internal/ethverify"
)

// PostgresStore backs the Store interface using PostgreSQL via pgxpool.
// Every firm-owned query includes an explicit WHERE firm_id = $1 clause.
type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

var _ Store = (*PostgresStore)(nil)

func (s *PostgresStore) Mode() string { return "postgres" }

func (s *PostgresStore) ListFirms(ctx context.Context) ([]domain.Firm, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, stripe_customer_id, created_at, updated_at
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
			&f.LogoURL, &f.JurisdictionState, &f.SubscriptionStatus, &f.StripeCustomerID,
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
		SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, stripe_customer_id, created_at, updated_at
		FROM firms
		WHERE id = $1
	`, firmID).Scan(
		&f.ID, &f.Name, &f.Slug, &f.BrandPrimaryColor,
		&f.LogoURL, &f.JurisdictionState, &f.SubscriptionStatus, &f.StripeCustomerID,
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
		SELECT id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, stripe_customer_id, created_at, updated_at
		FROM firms
		WHERE slug = $1
	`, slug).Scan(
		&f.ID, &f.Name, &f.Slug, &f.BrandPrimaryColor,
		&f.LogoURL, &f.JurisdictionState, &f.SubscriptionStatus, &f.StripeCustomerID,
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
			(SELECT ci.due_at FROM check_ins ci WHERE ci.firm_id = $1 AND ci.trust_case_id = tc.id AND ci.status IN ('pending', 'overdue') ORDER BY ci.due_at ASC LIMIT 1),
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
		Invitations:    []domain.CaseInvitation{},
		Vaults:         []domain.Vault{},
		Signers:        []domain.VaultSigner{},
		AssetInventory: []domain.AssetInventoryItem{},
		Documents:      []domain.Document{},
		CheckIns:       []domain.CheckIn{},
		AuditLogs:      []domain.AuditLog{},
	}

	if iRows, err := s.pool.Query(ctx, `
		SELECT id, firm_id, trust_case_id, invited_by_user_id, email, role, expires_at, accepted_at, created_at
		FROM case_invitations WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY created_at DESC
	`, firmID, caseID); err == nil {
		defer iRows.Close()
		for iRows.Next() {
			var inv domain.CaseInvitation
			if err := iRows.Scan(&inv.ID, &inv.FirmID, &inv.TrustCaseID, &inv.InvitedByUserID, &inv.Email, &inv.Role, &inv.ExpiresAt, &inv.AcceptedAt, &inv.CreatedAt); err != nil {
				return domain.TrustCaseDetail{}, err
			}
			detail.Invitations = append(detail.Invitations, inv)
		}
	} else {
		return domain.TrustCaseDetail{}, err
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
	for _, ci := range detail.CheckIns {
		if ci.Status != "pending" && ci.Status != "overdue" {
			continue
		}
		if detail.TrustCase.NextCheckInAt == nil || ci.DueAt.Before(*detail.TrustCase.NextCheckInAt) {
			t := ci.DueAt
			detail.TrustCase.NextCheckInAt = &t
		}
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

func (s *PostgresStore) UpdateTrustCaseStatus(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, nextStatus string) (domain.TrustCase, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.TrustCase{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var current string
	if err := tx.QueryRow(ctx, `
		SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE
	`, firmID, caseID).Scan(&current); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.TrustCase{}, ErrNotFound
		}
		return domain.TrustCase{}, err
	}
	if !domain.ValidateStatusTransition(current, nextStatus) {
		return domain.TrustCase{}, ErrInvalidTransition
	}
	var hasVerified bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM vaults WHERE firm_id = $1 AND trust_case_id = $2 AND is_verified = true)
	`, firmID, caseID).Scan(&hasVerified); err != nil {
		return domain.TrustCase{}, err
	}
	if nextStatus == domain.CaseStatusVaultPending {
		var signerCount int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM vault_signers vs
			JOIN vaults v ON v.id = vs.vault_id AND v.firm_id = $1
			WHERE vs.firm_id = $1 AND v.trust_case_id = $2
		`, firmID, caseID).Scan(&signerCount); err != nil {
			return domain.TrustCase{}, err
		}
		if signerCount == 0 {
			return domain.TrustCase{}, ErrSignersRequired
		}
	}
	if current == domain.CaseStatusVaultPending && nextStatus == domain.CaseStatusOnboarding && hasVerified {
		return domain.TrustCase{}, ErrVaultAlreadyDeployed
	}
	if (nextStatus == domain.CaseStatusActive || nextStatus == domain.CaseStatusCheckInDue || nextStatus == domain.CaseStatusTriggered) && !hasVerified {
		return domain.TrustCase{}, ErrVaultNotVerified
	}

	var tc domain.TrustCase
	if err := tx.QueryRow(ctx, `
		UPDATE trust_cases SET status = $3, updated_at = now()
		WHERE firm_id = $1 AND id = $2
		RETURNING id, firm_id, client_id, attorney_id, trust_name, governing_state, key_topology, status, created_at, updated_at
	`, firmID, caseID, nextStatus).Scan(
		&tc.ID, &tc.FirmID, &tc.ClientID, &tc.AttorneyID,
		&tc.TrustName, &tc.GoverningState, &tc.KeyTopology, &tc.Status,
		&tc.CreatedAt, &tc.UpdatedAt,
	); err != nil {
		return domain.TrustCase{}, err
	}

	meta, _ := json.Marshal(map[string]any{"from": current, "to": nextStatus})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'trust_case.status_changed', $4)
	`, firmID, tc.ID, actorUserID, meta); err != nil {
		return domain.TrustCase{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.TrustCase{}, err
	}
	return tc, nil
}

func (s *PostgresStore) CreateInvitation(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.CreateInvitationInput) (domain.CaseInvitation, string, error) {
	rawToken, tokenHash, err := GenerateInviteToken()
	if err != nil {
		return domain.CaseInvitation{}, "", err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.CaseInvitation{}, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `
		SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE
	`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CaseInvitation{}, "", ErrNotFound
		}
		return domain.CaseInvitation{}, "", err
	}
	if status == domain.CaseStatusArchived || status == domain.CaseStatusTriggered {
		return domain.CaseInvitation{}, "", ErrCaseLocked
	}

	expiresAt := time.Now().UTC().Add(7 * 24 * time.Hour)
	var inv domain.CaseInvitation
	err = tx.QueryRow(ctx, `
		INSERT INTO case_invitations (firm_id, trust_case_id, invited_by_user_id, email, role, token_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, firm_id, trust_case_id, invited_by_user_id, email, role, expires_at, accepted_at, created_at
	`, firmID, caseID, actorUserID, strings.ToLower(strings.TrimSpace(input.Email)), input.Role, tokenHash, expiresAt).Scan(
		&inv.ID, &inv.FirmID, &inv.TrustCaseID, &inv.InvitedByUserID,
		&inv.Email, &inv.Role, &inv.ExpiresAt, &inv.AcceptedAt, &inv.CreatedAt,
	)
	if err != nil {
		return domain.CaseInvitation{}, "", err
	}

	if status == domain.CaseStatusDraft {
		if _, err := tx.Exec(ctx, `
			UPDATE trust_cases SET status = 'onboarding', updated_at = now()
			WHERE firm_id = $1 AND id = $2
		`, firmID, caseID); err != nil {
			return domain.CaseInvitation{}, "", err
		}
	}

	meta, _ := json.Marshal(map[string]any{"role": inv.Role, "expires_at": inv.ExpiresAt.Format(time.RFC3339)})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'invitation.created', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.CaseInvitation{}, "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.CaseInvitation{}, "", err
	}
	return inv, rawToken, nil
}

func (s *PostgresStore) GetInvitationPreviewByToken(ctx context.Context, rawToken string) (domain.InvitationPreview, error) {
	var p domain.InvitationPreview
	err := s.pool.QueryRow(ctx, `
		SELECT f.name, f.slug, f.brand_primary_color, tc.trust_name, tc.governing_state, ci.role, ci.email, ci.expires_at, ci.accepted_at
		FROM case_invitations ci
		JOIN firms f ON f.id = ci.firm_id
		JOIN trust_cases tc ON tc.id = ci.trust_case_id AND tc.firm_id = ci.firm_id
		WHERE ci.token_hash = $1
	`, HashInviteToken(rawToken)).Scan(
		&p.FirmName, &p.FirmSlug, &p.BrandPrimaryColor,
		&p.TrustName, &p.GoverningState,
		&p.Role, &p.Email, &p.ExpiresAt, &p.AcceptedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.InvitationPreview{}, ErrNotFound
	}
	return p, err
}

func (s *PostgresStore) AcceptInvitation(ctx context.Context, rawToken, fullName string) (domain.AcceptInvitationResponse, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.AcceptInvitationResponse{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var inv domain.CaseInvitation
	var firmSlug string
	err = tx.QueryRow(ctx, `
		SELECT ci.id, ci.firm_id, ci.trust_case_id, ci.invited_by_user_id, ci.email, ci.role, ci.expires_at, ci.accepted_at, ci.created_at, f.slug
		FROM case_invitations ci
		JOIN firms f ON f.id = ci.firm_id
		WHERE ci.token_hash = $1
		FOR UPDATE OF ci
	`, HashInviteToken(rawToken)).Scan(
		&inv.ID, &inv.FirmID, &inv.TrustCaseID, &inv.InvitedByUserID,
		&inv.Email, &inv.Role, &inv.ExpiresAt, &inv.AcceptedAt, &inv.CreatedAt, &firmSlug,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.AcceptInvitationResponse{}, ErrNotFound
	}
	if err != nil {
		return domain.AcceptInvitationResponse{}, err
	}
	if inv.AcceptedAt != nil {
		return domain.AcceptInvitationResponse{}, ErrInvitationUsed
	}
	if time.Now().UTC().After(inv.ExpiresAt) {
		return domain.AcceptInvitationResponse{}, ErrInvitationExpired
	}

	if err := tx.QueryRow(ctx, `
		UPDATE case_invitations SET accepted_at = now()
		WHERE id = $1 AND accepted_at IS NULL
		RETURNING accepted_at
	`, inv.ID).Scan(&inv.AcceptedAt); err != nil {
		return domain.AcceptInvitationResponse{}, err
	}

	meta, _ := json.Marshal(map[string]any{"role": inv.Role, "full_name": strings.TrimSpace(fullName)})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, action, metadata)
		VALUES ($1, $2, 'invitation.accepted', $3)
	`, inv.FirmID, inv.TrustCaseID, meta); err != nil {
		return domain.AcceptInvitationResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.AcceptInvitationResponse{}, err
	}
	return domain.AcceptInvitationResponse{
		Invitation:  inv,
		TrustCaseID: inv.TrustCaseID,
		FirmSlug:    firmSlug,
		Role:        inv.Role,
	}, nil
}

func (s *PostgresStore) AddAssetInventory(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.CreateAssetInventoryInput) (domain.AssetInventoryItem, error) {
	if input.EncryptedNotes != nil {
		if err := domain.ValidateEncryptedEnvelope(input.EncryptedNotes); err != nil {
			return domain.AssetInventoryItem{}, err
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.AssetInventoryItem{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.AssetInventoryItem{}, ErrNotFound
		}
		return domain.AssetInventoryItem{}, err
	}
	if status == domain.CaseStatusArchived {
		return domain.AssetInventoryItem{}, ErrCaseLocked
	}

	var notesBytes []byte
	if input.EncryptedNotes != nil {
		notesBytes, err = json.Marshal(input.EncryptedNotes)
		if err != nil {
			return domain.AssetInventoryItem{}, err
		}
	}

	var pubID, netHint *string
	if v := strings.TrimSpace(input.PublicIdentifier); v != "" {
		pubID = &v
	}
	if v := strings.TrimSpace(input.NetworkHint); v != "" {
		netHint = &v
	}

	var item domain.AssetInventoryItem
	var retNotes []byte
	err = tx.QueryRow(ctx, `
		INSERT INTO asset_inventory (firm_id, trust_case_id, asset_category, institution_or_label, public_identifier, network_hint, encrypted_notes)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, firm_id, trust_case_id, asset_category, institution_or_label, public_identifier, network_hint, encrypted_notes, created_at, updated_at
	`, firmID, caseID, input.AssetCategory, strings.TrimSpace(input.InstitutionOrLabel), pubID, netHint, notesBytes).Scan(
		&item.ID, &item.FirmID, &item.TrustCaseID, &item.AssetCategory,
		&item.InstitutionOrLabel, &item.PublicIdentifier, &item.NetworkHint,
		&retNotes, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return domain.AssetInventoryItem{}, err
	}
	if len(retNotes) > 0 && string(retNotes) != "null" {
		var env domain.EncryptedEnvelope
		if err := json.Unmarshal(retNotes, &env); err == nil {
			item.EncryptedNotes = &env
		}
	}

	meta, _ := json.Marshal(map[string]any{
		"asset_category":      item.AssetCategory,
		"has_encrypted_notes": item.EncryptedNotes != nil,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'asset_inventory.added', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.AssetInventoryItem{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.AssetInventoryItem{}, err
	}
	return item, nil
}

func (s *PostgresStore) DeleteAssetInventory(ctx context.Context, firmID, caseID, assetID, actorUserID uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	if status == domain.CaseStatusArchived || status == domain.CaseStatusTriggered {
		return ErrCaseLocked
	}

	tag, err := tx.Exec(ctx, `
		DELETE FROM asset_inventory WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
	`, firmID, caseID, assetID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	meta, _ := json.Marshal(map[string]any{"asset_id": assetID.String()})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'asset_inventory.removed', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *PostgresStore) UpdateSignerEncryptedHint(ctx context.Context, firmID, caseID, signerID, actorUserID uuid.UUID, input domain.UpdateSignerEncryptedHintInput) (domain.VaultSigner, error) {
	if err := domain.ValidateEncryptedEnvelope(input.EncryptedLocationHint); err != nil {
		return domain.VaultSigner{}, err
	}
	envBytes, err := json.Marshal(input.EncryptedLocationHint)
	if err != nil {
		return domain.VaultSigner{}, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.VaultSigner{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.VaultSigner{}, ErrNotFound
		}
		return domain.VaultSigner{}, err
	}
	if status == domain.CaseStatusArchived {
		return domain.VaultSigner{}, ErrCaseLocked
	}

	var sg domain.VaultSigner
	var retEnv []byte
	err = tx.QueryRow(ctx, `
		UPDATE vault_signers vs
		SET encrypted_location_hint = $4
		FROM vaults v
		WHERE vs.vault_id = v.id
		  AND v.firm_id = $1
		  AND v.trust_case_id = $2
		  AND vs.firm_id = $1
		  AND vs.id = $3
		RETURNING vs.id, vs.firm_id, vs.vault_id, vs.user_id, vs.signer_role, vs.signer_type, vs.wallet_address, vs.hardware_label, vs.encrypted_location_hint, vs.verification_signature, vs.verified_at, vs.created_at
	`, firmID, caseID, signerID, envBytes).Scan(
		&sg.ID, &sg.FirmID, &sg.VaultID, &sg.UserID, &sg.SignerRole, &sg.SignerType,
		&sg.WalletAddress, &sg.HardwareLabel, &retEnv, &sg.VerificationSignature, &sg.VerifiedAt, &sg.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.VaultSigner{}, ErrNotFound
	}
	if err != nil {
		return domain.VaultSigner{}, err
	}
	if len(retEnv) > 0 && string(retEnv) != "null" {
		var env domain.EncryptedEnvelope
		if err := json.Unmarshal(retEnv, &env); err == nil {
			sg.EncryptedLocationHint = &env
		}
	}

	meta, _ := json.Marshal(map[string]any{
		"signer_role": sg.SignerRole,
		"alg":         input.EncryptedLocationHint.Alg,
		"kdf":         input.EncryptedLocationHint.KDF,
		"iterations":  input.EncryptedLocationHint.Iterations,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'signer.encrypted_hint_updated', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.VaultSigner{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.VaultSigner{}, err
	}
	return sg, nil
}

func (s *PostgresStore) IssueSignerChallenge(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.SignerChallengeInput) (domain.SignerChallengeResponse, error) {
	checksumAddr, err := ethverify.NormalizeAddress(input.WalletAddress)
	if err != nil {
		return domain.SignerChallengeResponse{}, ErrInvalidAddress
	}
	chainID := input.ChainID
	if chainID == 0 {
		chainID = 84532
	}
	signerType := strings.TrimSpace(input.SignerType)
	if signerType == "" {
		signerType = "hardware_wallet"
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.SignerChallengeResponse{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.SignerChallengeResponse{}, ErrNotFound
		}
		return domain.SignerChallengeResponse{}, err
	}
	if status == domain.CaseStatusArchived || status == domain.CaseStatusTriggered {
		return domain.SignerChallengeResponse{}, ErrCaseLocked
	}

	var vaultID uuid.UUID
	var vaultVerified bool
	err = tx.QueryRow(ctx, `SELECT id, is_verified FROM vaults WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY created_at ASC LIMIT 1`, firmID, caseID).Scan(&vaultID, &vaultVerified)
	if errors.Is(err, pgx.ErrNoRows) {
		pendingAddr := "pending-safe-" + caseID.String()[:8]
		if err := tx.QueryRow(ctx, `
			INSERT INTO vaults (firm_id, trust_case_id, chain_family, chain_id, vault_address, safe_version, threshold, signer_count, is_verified)
			VALUES ($1, $2, 'evm', $3, $4, '1.4.1', 2, 3, false)
			RETURNING id
		`, firmID, caseID, chainID, pendingAddr).Scan(&vaultID); err != nil {
			return domain.SignerChallengeResponse{}, err
		}
	} else if err != nil {
		return domain.SignerChallengeResponse{}, err
	} else if vaultVerified {
		return domain.SignerChallengeResponse{}, ErrVaultAlreadyDeployed
	}

	var dupExists bool
	if err := tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM vault_signers
			WHERE firm_id = $1 AND vault_id = $2 AND lower(wallet_address) = lower($3) AND signer_role <> $4
		)
	`, firmID, vaultID, checksumAddr, input.SignerRole).Scan(&dupExists); err != nil {
		return domain.SignerChallengeResponse{}, err
	}
	if dupExists {
		return domain.SignerChallengeResponse{}, ErrDuplicateSignerAddress
	}

	nonce, err := GenerateChallengeNonce()
	if err != nil {
		return domain.SignerChallengeResponse{}, err
	}
	expiresAt := time.Now().UTC().Add(15 * time.Minute).Truncate(time.Second)

	var labelPtr *string
	if l := strings.TrimSpace(input.HardwareLabel); l != "" {
		labelPtr = &l
	}

	var signer domain.VaultSigner
	err = tx.QueryRow(ctx, `SELECT id FROM vault_signers WHERE firm_id = $1 AND vault_id = $2 AND signer_role = $3`, firmID, vaultID, input.SignerRole).Scan(&signer.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		err = tx.QueryRow(ctx, `
			INSERT INTO vault_signers (firm_id, vault_id, signer_role, signer_type, wallet_address, hardware_label, verification_nonce, verification_expires_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, firm_id, vault_id, user_id, signer_role, signer_type, wallet_address, hardware_label, verification_signature, verified_at, created_at
		`, firmID, vaultID, input.SignerRole, signerType, checksumAddr, labelPtr, nonce, expiresAt).Scan(
			&signer.ID, &signer.FirmID, &signer.VaultID, &signer.UserID,
			&signer.SignerRole, &signer.SignerType, &signer.WalletAddress,
			&signer.HardwareLabel, &signer.VerificationSignature, &signer.VerifiedAt, &signer.CreatedAt,
		)
	} else if err == nil {
		err = tx.QueryRow(ctx, `
			UPDATE vault_signers
			SET wallet_address = $3, signer_type = $4, hardware_label = COALESCE($5, hardware_label),
			    verification_nonce = $6, verification_expires_at = $7,
			    verified_at = CASE WHEN lower(wallet_address) = lower($3) THEN verified_at ELSE NULL END,
			    verification_signature = CASE WHEN lower(wallet_address) = lower($3) THEN verification_signature ELSE NULL END
			WHERE firm_id = $1 AND id = $2
			RETURNING id, firm_id, vault_id, user_id, signer_role, signer_type, wallet_address, hardware_label, verification_signature, verified_at, created_at
		`, firmID, signer.ID, checksumAddr, signerType, labelPtr, nonce, expiresAt).Scan(
			&signer.ID, &signer.FirmID, &signer.VaultID, &signer.UserID,
			&signer.SignerRole, &signer.SignerType, &signer.WalletAddress,
			&signer.HardwareLabel, &signer.VerificationSignature, &signer.VerifiedAt, &signer.CreatedAt,
		)
	}
	if err != nil {
		return domain.SignerChallengeResponse{}, err
	}

	meta, _ := json.Marshal(map[string]any{"signer_role": signer.SignerRole, "wallet_address": signer.WalletAddress})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'signer.challenge_issued', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.SignerChallengeResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.SignerChallengeResponse{}, err
	}
	msg := ethverify.BuildSignerChallengeMessage(caseID.String(), signer.SignerRole, signer.WalletAddress, nonce, expiresAt)
	return domain.SignerChallengeResponse{
		Signer:           signer,
		ChallengeMessage: msg,
		Nonce:            nonce,
		ExpiresAt:        expiresAt,
	}, nil
}

func (s *PostgresStore) VerifySignerSignature(ctx context.Context, firmID, caseID, signerID, actorUserID uuid.UUID, signature string) (domain.VaultSigner, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.VaultSigner{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var signer domain.VaultSigner
	var nonce *string
	var expiresAt *time.Time
	var caseStatus string
	var vaultVerified bool
	err = tx.QueryRow(ctx, `
		SELECT vs.id, vs.firm_id, vs.vault_id, vs.signer_role, vs.wallet_address, vs.verification_nonce, vs.verification_expires_at, tc.status, v.is_verified
		FROM vault_signers vs
		JOIN vaults v ON v.id = vs.vault_id AND v.firm_id = $1
		JOIN trust_cases tc ON tc.id = v.trust_case_id AND tc.firm_id = $1
		WHERE vs.firm_id = $1 AND v.trust_case_id = $2 AND vs.id = $3
		FOR UPDATE OF vs
	`, firmID, caseID, signerID).Scan(
		&signer.ID, &signer.FirmID, &signer.VaultID, &signer.SignerRole, &signer.WalletAddress, &nonce, &expiresAt, &caseStatus, &vaultVerified,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.VaultSigner{}, ErrNotFound
	}
	if err != nil {
		return domain.VaultSigner{}, err
	}
	if caseStatus == domain.CaseStatusArchived || caseStatus == domain.CaseStatusTriggered {
		return domain.VaultSigner{}, ErrCaseLocked
	}
	if vaultVerified {
		return domain.VaultSigner{}, ErrVaultAlreadyDeployed
	}
	if nonce == nil || *nonce == "" || expiresAt == nil {
		return domain.VaultSigner{}, ErrChallengeMissing
	}
	if time.Now().UTC().After(*expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE vault_signers SET verification_nonce = NULL, verification_expires_at = NULL WHERE firm_id = $1 AND id = $2`, firmID, signerID)
		_ = tx.Commit(ctx)
		return domain.VaultSigner{}, ErrChallengeExpired
	}

	msg := ethverify.BuildSignerChallengeMessage(caseID.String(), signer.SignerRole, signer.WalletAddress, *nonce, *expiresAt)
	if _, err := ethverify.VerifyEIP191(msg, signature, signer.WalletAddress); err != nil {
		return domain.VaultSigner{}, ErrSignatureMismatch
	}

	sig := strings.TrimSpace(signature)
	err = tx.QueryRow(ctx, `
		UPDATE vault_signers
		SET verification_signature = $3, verified_at = now(), verification_nonce = NULL, verification_expires_at = NULL
		WHERE firm_id = $1 AND id = $2
		RETURNING id, firm_id, vault_id, user_id, signer_role, signer_type, wallet_address, hardware_label, verification_signature, verified_at, created_at
	`, firmID, signerID, sig).Scan(
		&signer.ID, &signer.FirmID, &signer.VaultID, &signer.UserID,
		&signer.SignerRole, &signer.SignerType, &signer.WalletAddress,
		&signer.HardwareLabel, &signer.VerificationSignature, &signer.VerifiedAt, &signer.CreatedAt,
	)
	if err != nil {
		return domain.VaultSigner{}, err
	}

	_, _ = tx.Exec(ctx, `
		UPDATE trust_cases SET status = 'vault_pending', updated_at = now()
		WHERE firm_id = $1 AND id = $2 AND status IN ('draft', 'onboarding')
	`, firmID, caseID)

	meta, _ := json.Marshal(map[string]any{"signer_role": signer.SignerRole, "wallet_address": signer.WalletAddress, "method": "eip191"})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'signer.verified', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.VaultSigner{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.VaultSigner{}, err
	}
	return signer, nil
}

func (s *PostgresStore) FinalizeVaultDeployment(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.DeployVaultInput) (domain.Vault, error) {
	checksumVault, err := ethverify.NormalizeAddress(input.VaultAddress)
	if err != nil {
		return domain.Vault{}, ErrInvalidAddress
	}
	chainID := input.ChainID
	if chainID == 0 {
		chainID = 84532
	}
	threshold := input.Threshold
	if threshold < 1 {
		threshold = 2
	}
	safeVersion := strings.TrimSpace(input.SafeVersion)
	if safeVersion == "" {
		safeVersion = "1.4.1"
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Vault{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var caseStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&caseStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Vault{}, ErrNotFound
		}
		return domain.Vault{}, err
	}
	if caseStatus == domain.CaseStatusArchived || caseStatus == domain.CaseStatusTriggered {
		return domain.Vault{}, ErrCaseLocked
	}
	var vaultVerified bool
	if err := tx.QueryRow(ctx, `SELECT is_verified FROM vaults WHERE firm_id = $1 AND trust_case_id = $2 ORDER BY created_at ASC LIMIT 1 FOR UPDATE`, firmID, caseID).Scan(&vaultVerified); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Vault{}, ErrUnverifiedSigners
		}
		return domain.Vault{}, err
	}
	if vaultVerified {
		return domain.Vault{}, ErrVaultAlreadyDeployed
	}

	var verifiedCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM vault_signers vs
		JOIN vaults v ON v.id = vs.vault_id AND v.firm_id = $1
		WHERE vs.firm_id = $1 AND v.trust_case_id = $2 AND vs.verified_at IS NOT NULL
	`, firmID, caseID).Scan(&verifiedCount); err != nil {
		return domain.Vault{}, err
	}
	if verifiedCount < 3 {
		return domain.Vault{}, ErrUnverifiedSigners
	}

	var v domain.Vault
	err = tx.QueryRow(ctx, `
		UPDATE vaults
		SET chain_id = $3, vault_address = $4, safe_version = $5, deployment_tx_hash = $6, threshold = $7, signer_count = $8, is_verified = true, updated_at = now()
		WHERE firm_id = $1 AND trust_case_id = $2
		RETURNING id, firm_id, trust_case_id, chain_family, chain_id, vault_address, descriptor, safe_version, deployment_tx_hash, threshold, signer_count, is_verified, created_at, updated_at
	`, firmID, caseID, chainID, checksumVault, safeVersion, strings.TrimSpace(input.DeploymentTxHash), threshold, verifiedCount).Scan(
		&v.ID, &v.FirmID, &v.TrustCaseID, &v.ChainFamily, &v.ChainID, &v.VaultAddress,
		&v.Descriptor, &v.SafeVersion, &v.DeploymentTxHash, &v.Threshold, &v.SignerCount,
		&v.IsVerified, &v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Vault{}, ErrNotFound
	}
	if err != nil {
		return domain.Vault{}, err
	}

	_, _ = tx.Exec(ctx, `UPDATE trust_cases SET status = 'active', updated_at = now() WHERE firm_id = $1 AND id = $2`, firmID, caseID)

	meta, _ := json.Marshal(map[string]any{
		"chain_id":           chainID,
		"vault_address":      checksumVault,
		"safe_version":       safeVersion,
		"threshold":          threshold,
		"signer_count":       verifiedCount,
		"platform_keys_held": 0,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'vault.deployed', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.Vault{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Vault{}, err
	}
	return v, nil
}

func (s *PostgresStore) GetVaultByID(ctx context.Context, firmID, caseID, vaultID uuid.UUID) (domain.Vault, error) {
	var v domain.Vault
	err := s.pool.QueryRow(ctx, `
		SELECT id, firm_id, trust_case_id, chain_family, chain_id, vault_address, descriptor, safe_version, deployment_tx_hash, threshold, signer_count, is_verified, created_at, updated_at
		FROM vaults
		WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
	`, firmID, caseID, vaultID).Scan(
		&v.ID, &v.FirmID, &v.TrustCaseID, &v.ChainFamily, &v.ChainID, &v.VaultAddress,
		&v.Descriptor, &v.SafeVersion, &v.DeploymentTxHash, &v.Threshold, &v.SignerCount,
		&v.IsVerified, &v.CreatedAt, &v.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Vault{}, ErrNotFound
	}
	return v, err
}

func (s *PostgresStore) CreateDocumentRecord(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, docType, storagePath, sha256Hash string) (domain.Document, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.Document{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Document{}, ErrNotFound
		}
		return domain.Document{}, err
	}
	if status == domain.CaseStatusArchived {
		return domain.Document{}, ErrCaseLocked
	}

	var doc domain.Document
	err = tx.QueryRow(ctx, `
		INSERT INTO documents (firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id)
		VALUES (
			$1, $2, $3, $4, $5,
			COALESCE((SELECT MAX(version) FROM documents WHERE firm_id = $1 AND trust_case_id = $2 AND doc_type = $3), 0) + 1,
			$6
		)
		RETURNING id, firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id, generated_at
	`, firmID, caseID, docType, storagePath, sha256Hash, actorUserID).Scan(
		&doc.ID, &doc.FirmID, &doc.TrustCaseID, &doc.DocType, &doc.StoragePath,
		&doc.SHA256Hash, &doc.Version, &doc.GeneratedByUserID, &doc.GeneratedAt,
	)
	if err != nil {
		return domain.Document{}, err
	}

	meta, _ := json.Marshal(map[string]any{
		"doc_type":    doc.DocType,
		"version":     doc.Version,
		"sha256_hash": doc.SHA256Hash,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'document.generated', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.Document{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Document{}, err
	}
	return doc, nil
}

func (s *PostgresStore) GetDocumentByID(ctx context.Context, firmID, caseID, docID uuid.UUID) (domain.Document, error) {
	var doc domain.Document
	err := s.pool.QueryRow(ctx, `
		SELECT id, firm_id, trust_case_id, doc_type, storage_path, sha256_hash, version, generated_by_user_id, generated_at
		FROM documents
		WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
	`, firmID, caseID, docID).Scan(
		&doc.ID, &doc.FirmID, &doc.TrustCaseID, &doc.DocType, &doc.StoragePath,
		&doc.SHA256Hash, &doc.Version, &doc.GeneratedByUserID, &doc.GeneratedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Document{}, ErrNotFound
	}
	return doc, err
}

func (s *PostgresStore) UpdateDocumentHash(ctx context.Context, firmID, caseID, docID uuid.UUID, sha256Hash string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE documents SET sha256_hash = $4 WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
	`, firmID, caseID, docID, sha256Hash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) ScheduleCheckIn(ctx context.Context, firmID, caseID, actorUserID uuid.UUID, input domain.ScheduleCheckInInput) (domain.CheckIn, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.CheckIn{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CheckIn{}, ErrNotFound
		}
		return domain.CheckIn{}, err
	}
	if status == domain.CaseStatusArchived || status == domain.CaseStatusTriggered {
		return domain.CheckIn{}, ErrCaseLocked
	}

	var hasVerified bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM vaults WHERE firm_id = $1 AND trust_case_id = $2 AND is_verified = true)`, firmID, caseID).Scan(&hasVerified); err != nil {
		return domain.CheckIn{}, err
	}
	if !hasVerified {
		return domain.CheckIn{}, ErrVaultNotVerified
	}

	var signerRole string
	if err := tx.QueryRow(ctx, `
		SELECT vs.signer_role
		FROM vault_signers vs
		JOIN vaults v ON v.id = vs.vault_id AND v.firm_id = $1
		WHERE vs.firm_id = $1 AND v.trust_case_id = $2 AND vs.id = $3
	`, firmID, caseID, input.VaultSignerID).Scan(&signerRole); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CheckIn{}, ErrNotFound
		}
		return domain.CheckIn{}, err
	}

	now := time.Now().UTC().Truncate(time.Second)
	dueAt := now.AddDate(1, 0, 0)
	if input.DueAt != nil && !input.DueAt.IsZero() {
		dueAt = input.DueAt.UTC().Truncate(time.Second)
	}

	var ci domain.CheckIn
	if err := tx.QueryRow(ctx, `
		INSERT INTO check_ins (firm_id, trust_case_id, vault_signer_id, due_at, status)
		VALUES ($1, $2, $3, $4, 'pending')
		RETURNING id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at
	`, firmID, caseID, input.VaultSignerID, dueAt).Scan(
		&ci.ID, &ci.FirmID, &ci.TrustCaseID, &ci.VaultSignerID, &ci.DueAt,
		&ci.CompletedAt, &ci.VerificationSignature, &ci.Status, &ci.CreatedAt,
	); err != nil {
		return domain.CheckIn{}, err
	}

	meta, _ := json.Marshal(map[string]any{
		"check_in_id": ci.ID.String(),
		"signer_role": signerRole,
		"due_at":      dueAt.Format(time.RFC3339),
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'checkin.scheduled', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.CheckIn{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE trust_cases SET updated_at = now() WHERE firm_id = $1 AND id = $2`, firmID, caseID); err != nil {
		return domain.CheckIn{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.CheckIn{}, err
	}
	return ci, nil
}

func (s *PostgresStore) IssueCheckInChallenge(ctx context.Context, firmID, caseID, checkInID, actorUserID uuid.UUID) (domain.CheckInChallengeResponse, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.CheckInChallengeResponse{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CheckInChallengeResponse{}, ErrNotFound
		}
		return domain.CheckInChallengeResponse{}, err
	}
	if status == domain.CaseStatusArchived || status == domain.CaseStatusTriggered {
		return domain.CheckInChallengeResponse{}, ErrCaseLocked
	}

	var ci domain.CheckIn
	var signerRole, walletAddress string
	err = tx.QueryRow(ctx, `
		SELECT ci.id, ci.firm_id, ci.trust_case_id, ci.vault_signer_id, ci.due_at, ci.completed_at, ci.verification_signature, ci.status, ci.created_at,
		       vs.signer_role, vs.wallet_address
		FROM check_ins ci
		JOIN vault_signers vs ON vs.id = ci.vault_signer_id AND vs.firm_id = $1
		WHERE ci.firm_id = $1 AND ci.trust_case_id = $2 AND ci.id = $3
		FOR UPDATE OF ci
	`, firmID, caseID, checkInID).Scan(
		&ci.ID, &ci.FirmID, &ci.TrustCaseID, &ci.VaultSignerID, &ci.DueAt, &ci.CompletedAt,
		&ci.VerificationSignature, &ci.Status, &ci.CreatedAt, &signerRole, &walletAddress,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CheckInChallengeResponse{}, ErrNotFound
	}
	if err != nil {
		return domain.CheckInChallengeResponse{}, err
	}
	if ci.Status == "completed" || ci.Status == "skipped" {
		return domain.CheckInChallengeResponse{}, ErrCheckInClosed
	}

	nonce, err := GenerateChallengeNonce()
	if err != nil {
		return domain.CheckInChallengeResponse{}, err
	}
	now := time.Now().UTC().Truncate(time.Second)
	expiresAt := now.Add(15 * time.Minute)
	encoded := EncodeCheckInNonce(nonce, expiresAt)

	if _, err := tx.Exec(ctx, `
		UPDATE check_ins SET verification_nonce = $4 WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
	`, firmID, caseID, checkInID, encoded); err != nil {
		return domain.CheckInChallengeResponse{}, err
	}

	meta, _ := json.Marshal(map[string]any{
		"check_in_id": ci.ID.String(),
		"signer_role": signerRole,
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'checkin.challenge_issued', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.CheckInChallengeResponse{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.CheckInChallengeResponse{}, err
	}

	msg := ethverify.BuildCheckInChallengeMessage(caseID.String(), ci.ID.String(), signerRole, walletAddress, nonce, expiresAt)
	return domain.CheckInChallengeResponse{
		CheckIn:             ci,
		ChallengeMessage:    msg,
		Nonce:               nonce,
		ExpiresAt:           expiresAt,
		SignerWalletAddress: walletAddress,
		SignerRole:          signerRole,
	}, nil
}

func (s *PostgresStore) VerifyCheckInSignature(ctx context.Context, firmID, caseID, checkInID, actorUserID uuid.UUID, signature string) (domain.VerifyCheckInResponse, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.VerifyCheckInResponse{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var caseStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&caseStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.VerifyCheckInResponse{}, ErrNotFound
		}
		return domain.VerifyCheckInResponse{}, err
	}
	if caseStatus == domain.CaseStatusArchived || caseStatus == domain.CaseStatusTriggered {
		return domain.VerifyCheckInResponse{}, ErrCaseLocked
	}

	var ci domain.CheckIn
	var rawNonce *string
	var signerRole, walletAddress string
	err = tx.QueryRow(ctx, `
		SELECT ci.id, ci.firm_id, ci.trust_case_id, ci.vault_signer_id, ci.due_at, ci.completed_at, ci.verification_nonce, ci.verification_signature, ci.status, ci.created_at,
		       vs.signer_role, vs.wallet_address
		FROM check_ins ci
		JOIN vault_signers vs ON vs.id = ci.vault_signer_id AND vs.firm_id = $1
		WHERE ci.firm_id = $1 AND ci.trust_case_id = $2 AND ci.id = $3
		FOR UPDATE OF ci
	`, firmID, caseID, checkInID).Scan(
		&ci.ID, &ci.FirmID, &ci.TrustCaseID, &ci.VaultSignerID, &ci.DueAt, &ci.CompletedAt,
		&rawNonce, &ci.VerificationSignature, &ci.Status, &ci.CreatedAt, &signerRole, &walletAddress,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.VerifyCheckInResponse{}, ErrNotFound
	}
	if err != nil {
		return domain.VerifyCheckInResponse{}, err
	}
	if ci.Status == "completed" || ci.Status == "skipped" {
		return domain.VerifyCheckInResponse{}, ErrCheckInClosed
	}
	if rawNonce == nil || *rawNonce == "" {
		return domain.VerifyCheckInResponse{}, ErrChallengeMissing
	}
	nonce, expiresAt, err := DecodeCheckInNonce(*rawNonce)
	if err != nil {
		return domain.VerifyCheckInResponse{}, ErrChallengeMissing
	}
	now := time.Now().UTC().Truncate(time.Second)
	if now.After(expiresAt) {
		_, _ = tx.Exec(ctx, `UPDATE check_ins SET verification_nonce = NULL WHERE firm_id = $1 AND id = $2`, firmID, checkInID)
		_ = tx.Commit(ctx)
		return domain.VerifyCheckInResponse{}, ErrChallengeExpired
	}

	msg := ethverify.BuildCheckInChallengeMessage(caseID.String(), ci.ID.String(), signerRole, walletAddress, nonce, expiresAt)
	if _, err := ethverify.VerifyEIP191(msg, signature, walletAddress); err != nil {
		return domain.VerifyCheckInResponse{}, ErrSignatureMismatch
	}

	sig := strings.TrimSpace(signature)
	err = tx.QueryRow(ctx, `
		UPDATE check_ins
		SET status = 'completed', completed_at = $4, verification_signature = $5, verification_nonce = NULL
		WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
		RETURNING id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at
	`, firmID, caseID, checkInID, now, sig).Scan(
		&ci.ID, &ci.FirmID, &ci.TrustCaseID, &ci.VaultSignerID, &ci.DueAt,
		&ci.CompletedAt, &ci.VerificationSignature, &ci.Status, &ci.CreatedAt,
	)
	if err != nil {
		return domain.VerifyCheckInResponse{}, err
	}

	nextDue := now.AddDate(1, 0, 0)
	var nextCI domain.CheckIn
	if err := tx.QueryRow(ctx, `
		INSERT INTO check_ins (firm_id, trust_case_id, vault_signer_id, due_at, status)
		VALUES ($1, $2, $3, $4, 'pending')
		RETURNING id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at
	`, firmID, caseID, ci.VaultSignerID, nextDue).Scan(
		&nextCI.ID, &nextCI.FirmID, &nextCI.TrustCaseID, &nextCI.VaultSignerID, &nextCI.DueAt,
		&nextCI.CompletedAt, &nextCI.VerificationSignature, &nextCI.Status, &nextCI.CreatedAt,
	); err != nil {
		return domain.VerifyCheckInResponse{}, err
	}

	if caseStatus == domain.CaseStatusCheckInDue {
		var overdueLeft bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM check_ins WHERE firm_id = $1 AND trust_case_id = $2 AND status = 'overdue')`, firmID, caseID).Scan(&overdueLeft); err != nil {
			return domain.VerifyCheckInResponse{}, err
		}
		if !overdueLeft {
			caseStatus = domain.CaseStatusActive
			if _, err := tx.Exec(ctx, `UPDATE trust_cases SET status = 'active', updated_at = now() WHERE firm_id = $1 AND id = $2`, firmID, caseID); err != nil {
				return domain.VerifyCheckInResponse{}, err
			}
		}
	}

	meta, _ := json.Marshal(map[string]any{
		"check_in_id":      ci.ID.String(),
		"signer_role":      signerRole,
		"next_check_in_id": nextCI.ID.String(),
		"next_due_at":      nextCI.DueAt.Format(time.RFC3339),
		"method":           "eip191",
	})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'checkin.completed', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.VerifyCheckInResponse{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.VerifyCheckInResponse{}, err
	}

	return domain.VerifyCheckInResponse{
		CheckIn:     ci,
		NextCheckIn: &nextCI,
		CaseStatus:  caseStatus,
	}, nil
}

func (s *PostgresStore) SkipCheckIn(ctx context.Context, firmID, caseID, checkInID, actorUserID uuid.UUID) (domain.CheckIn, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.CheckIn{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var caseStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM trust_cases WHERE firm_id = $1 AND id = $2 FOR UPDATE`, firmID, caseID).Scan(&caseStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CheckIn{}, ErrNotFound
		}
		return domain.CheckIn{}, err
	}
	if caseStatus == domain.CaseStatusArchived || caseStatus == domain.CaseStatusTriggered {
		return domain.CheckIn{}, ErrCaseLocked
	}

	var currentStatus string
	if err := tx.QueryRow(ctx, `SELECT status FROM check_ins WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3 FOR UPDATE`, firmID, caseID, checkInID).Scan(&currentStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CheckIn{}, ErrNotFound
		}
		return domain.CheckIn{}, err
	}
	if currentStatus == "completed" || currentStatus == "skipped" {
		return domain.CheckIn{}, ErrCheckInClosed
	}

	var ci domain.CheckIn
	if err := tx.QueryRow(ctx, `
		UPDATE check_ins SET status = 'skipped', verification_nonce = NULL
		WHERE firm_id = $1 AND trust_case_id = $2 AND id = $3
		RETURNING id, firm_id, trust_case_id, vault_signer_id, due_at, completed_at, verification_signature, status, created_at
	`, firmID, caseID, checkInID).Scan(
		&ci.ID, &ci.FirmID, &ci.TrustCaseID, &ci.VaultSignerID, &ci.DueAt,
		&ci.CompletedAt, &ci.VerificationSignature, &ci.Status, &ci.CreatedAt,
	); err != nil {
		return domain.CheckIn{}, err
	}

	if caseStatus == domain.CaseStatusCheckInDue {
		var overdueLeft bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM check_ins WHERE firm_id = $1 AND trust_case_id = $2 AND status = 'overdue')`, firmID, caseID).Scan(&overdueLeft); err != nil {
			return domain.CheckIn{}, err
		}
		if !overdueLeft {
			if _, err := tx.Exec(ctx, `UPDATE trust_cases SET status = 'active', updated_at = now() WHERE firm_id = $1 AND id = $2`, firmID, caseID); err != nil {
				return domain.CheckIn{}, err
			}
		}
	}

	meta, _ := json.Marshal(map[string]any{"check_in_id": ci.ID.String()})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (firm_id, trust_case_id, actor_user_id, action, metadata)
		VALUES ($1, $2, $3, 'checkin.skipped', $4)
	`, firmID, caseID, actorUserID, meta); err != nil {
		return domain.CheckIn{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.CheckIn{}, err
	}
	return ci, nil
}

func (s *PostgresStore) SweepOverdueCheckIns(ctx context.Context, firmID *uuid.UUID, now time.Time) (domain.CheckInSweepResult, error) {
	ts := now.UTC().Truncate(time.Second)
	res := domain.CheckInSweepResult{CheckedAt: ts}

	var firms []uuid.UUID
	if firmID != nil {
		firms = []uuid.UUID{*firmID}
	} else {
		rows, err := s.pool.Query(ctx, `SELECT id FROM firms`)
		if err != nil {
			return res, err
		}
		for rows.Next() {
			var id uuid.UUID
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return res, err
			}
			firms = append(firms, id)
		}
		rows.Close()
	}

	for _, fid := range firms {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			continue
		}
		rows, err := tx.Query(ctx, `
			UPDATE check_ins ci
			SET status = 'overdue'
			FROM trust_cases tc
			WHERE ci.trust_case_id = tc.id
			  AND ci.firm_id = $1
			  AND tc.firm_id = $1
			  AND tc.status NOT IN ('archived', 'triggered')
			  AND ci.status = 'pending'
			  AND ci.due_at < $2
			RETURNING ci.id, ci.trust_case_id, ci.due_at
		`, fid, ts)
		if err != nil {
			_ = tx.Rollback(ctx)
			continue
		}
		type hit struct {
			id     uuid.UUID
			caseID uuid.UUID
			dueAt  time.Time
		}
		var hits []hit
		caseSet := make(map[uuid.UUID]struct{})
		for rows.Next() {
			var h hit
			if err := rows.Scan(&h.id, &h.caseID, &h.dueAt); err == nil {
				hits = append(hits, h)
				caseSet[h.caseID] = struct{}{}
			}
		}
		rows.Close()

		for _, h := range hits {
			meta, _ := json.Marshal(map[string]any{
				"check_in_id": h.id.String(),
				"due_at":      h.dueAt.Format(time.RFC3339),
			})
			_, _ = tx.Exec(ctx, `
				INSERT INTO audit_logs (firm_id, trust_case_id, action, metadata)
				VALUES ($1, $2, 'checkin.overdue_detected', $3)
			`, fid, h.caseID, meta)
		}

		flagged := 0
		for cid := range caseSet {
			tag, err := tx.Exec(ctx, `
				UPDATE trust_cases SET status = 'check_in_due', updated_at = $3
				WHERE firm_id = $1 AND id = $2 AND status = 'active'
			`, fid, cid, ts)
			if err == nil {
				flagged += int(tag.RowsAffected())
			}
		}
		if err := tx.Commit(ctx); err == nil {
			res.MarkedOverdue += len(hits)
			res.CasesFlaggedDue += flagged
		}
	}
	return res, nil
}

func (s *PostgresStore) ListAuditLogs(ctx context.Context, firmID uuid.UUID, limit int) ([]domain.AuditLog, error) {
	return s.ListAuditLogsFiltered(ctx, firmID, nil, limit)
}

func (s *PostgresStore) ListAuditLogsFiltered(ctx context.Context, firmID uuid.UUID, caseID *uuid.UUID, limit int) ([]domain.AuditLog, error) {
	if limit <= 0 || limit > 1000 {
		limit = 50
	}
	var (
		rows pgx.Rows
		err  error
	)
	if caseID != nil {
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM trust_cases WHERE firm_id = $1 AND id = $2)`, firmID, *caseID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrNotFound
		}
		rows, err = s.pool.Query(ctx, `
			SELECT id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at
			FROM audit_logs
			WHERE firm_id = $1 AND trust_case_id = $2
			ORDER BY created_at DESC
			LIMIT $3
		`, firmID, *caseID, limit)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, firm_id, trust_case_id, actor_user_id, action, ip_hash, metadata, created_at
			FROM audit_logs
			WHERE firm_id = $1
			ORDER BY created_at DESC
			LIMIT $2
		`, firmID, limit)
	}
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

func (s *PostgresStore) UpdateFirmBilling(ctx context.Context, firmID uuid.UUID, subscriptionStatus string, stripeCustomerID *string) (domain.Firm, error) {
	var f domain.Firm
	err := s.pool.QueryRow(ctx, `
		UPDATE firms
		SET subscription_status = COALESCE(NULLIF($2, ''), subscription_status),
		    stripe_customer_id = COALESCE(NULLIF($3, ''), stripe_customer_id),
		    updated_at = now()
		WHERE id = $1
		RETURNING id, name, slug, brand_primary_color, logo_url, jurisdiction_state, subscription_status, stripe_customer_id, created_at, updated_at
	`, firmID, subscriptionStatus, stripeCustomerID).Scan(
		&f.ID, &f.Name, &f.Slug, &f.BrandPrimaryColor,
		&f.LogoURL, &f.JurisdictionState, &f.SubscriptionStatus, &f.StripeCustomerID,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Firm{}, ErrNotFound
	}
	return f, err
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
