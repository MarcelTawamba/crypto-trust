package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/store"
)

type ctxKey string

const principalCtxKey ctxKey = "crypto_trust_principal"

type Principal struct {
	UserID    uuid.UUID
	FirmID    uuid.UUID
	Role      string
	Email     string
	FullName  string
	IsSandbox bool
}

// TokenVerifier validates production bearer JWTs (e.g., Clerk Organizations).
type TokenVerifier interface {
	Verify(ctx context.Context, bearerToken string) (Principal, error)
}

var (
	sandboxUserID = uuid.MustParse("11111111-1111-1111-1111-111111111101")
	validRoles    = map[string]bool{
		domain.RoleFirmAdmin: true,
		domain.RoleAttorney:  true,
		domain.RoleClient:    true,
		domain.RoleSuccessor: true,
		domain.RoleAdvisor:   true,
	}
)

func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalCtxKey).(Principal)
	return p, ok
}

func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalCtxKey, p)
}

// Middleware authenticates requests and enforces tenant resolution.
// Outside sandbox mode, requests fail closed with 401 unless a valid bearer
// token is verified by verifier.
func Middleware(s store.Store, sandboxMode bool, verifier TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !sandboxMode {
				authHeader := r.Header.Get("Authorization")
				if !strings.HasPrefix(authHeader, "Bearer ") || verifier == nil {
					writeAuthError(w, http.StatusUnauthorized, "unauthorized", "missing or invalid bearer token")
					return
				}
				token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
				p, err := verifier.Verify(r.Context(), token)
				if err != nil {
					writeAuthError(w, http.StatusUnauthorized, "unauthorized", "token verification failed")
					return
				}
				next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
				return
			}

			firmRef := strings.TrimSpace(r.Header.Get("X-Sandbox-Firm"))
			if firmRef == "" {
				firmRef = "apex-estate-counsel"
			}

			var (
				firm domain.Firm
				err  error
			)
			if parsedID, parseErr := uuid.Parse(firmRef); parseErr == nil {
				firm, err = s.GetFirmByID(r.Context(), parsedID)
			} else {
				firm, err = s.GetFirmBySlug(r.Context(), firmRef)
			}
			if err != nil {
				writeAuthError(w, http.StatusForbidden, "tenant_not_found", "unknown sandbox firm")
				return
			}

			role := strings.TrimSpace(r.Header.Get("X-Sandbox-Role"))
			if role == "" {
				role = domain.RoleAttorney
			}
			if !validRoles[role] {
				writeAuthError(w, http.StatusForbidden, "invalid_role", "unsupported role")
				return
			}

			p := Principal{
				UserID:    sandboxUserID,
				FirmID:    firm.ID,
				Role:      role,
				Email:     "attorney@" + firm.Slug + ".example",
				FullName:  "Sandbox Counsel",
				IsSandbox: true,
			}
			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), p)))
		})
	}
}

// RequireRoles restricts a route to callers holding one of the allowed roles.
func RequireRoles(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]bool, len(roles))
	for _, r := range roles {
		allowed[r] = true
	}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, ok := PrincipalFromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "unauthorized", "missing principal")
				return
			}
			if !allowed[p.Role] {
				writeAuthError(w, http.StatusForbidden, "forbidden", "role not permitted for this action")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func writeAuthError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":   code,
		"message": msg,
	})
}
