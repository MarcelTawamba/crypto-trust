package store

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

var ErrNotFound = errors.New("resource not found")

// Store enforces explicit firm_id tenant scoping on every firm-owned query.
type Store interface {
	Mode() string
	ListFirms(ctx context.Context) ([]domain.Firm, error)
	GetFirmByID(ctx context.Context, firmID uuid.UUID) (domain.Firm, error)
	GetFirmBySlug(ctx context.Context, slug string) (domain.Firm, error)
	ListTrustCases(ctx context.Context, firmID uuid.UUID) ([]domain.TrustCase, error)
	GetTrustCaseDetail(ctx context.Context, firmID, caseID uuid.UUID) (domain.TrustCaseDetail, error)
	CreateTrustCase(ctx context.Context, firmID, actorUserID uuid.UUID, input domain.CreateTrustCaseInput) (domain.TrustCase, error)
	ListAuditLogs(ctx context.Context, firmID uuid.UUID, limit int) ([]domain.AuditLog, error)
	AppendAuditLog(ctx context.Context, entry domain.AuditLog) (domain.AuditLog, error)
}
