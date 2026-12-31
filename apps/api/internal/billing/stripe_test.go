package billing

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
)

func signStripePayload(t *testing.T, secret string, payload []byte, ts time.Time) string {
	t.Helper()
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(fmt.Sprintf("%d.%s", ts.Unix(), string(payload))))
	sig := hex.EncodeToString(mac.Sum(nil))
	return fmt.Sprintf("t=%d,v1=%s", ts.Unix(), sig)
}

func TestCatalogAndSummary(t *testing.T) {
	svc := NewService(Config{Enabled: false})
	firm := domain.Firm{
		ID:                 uuid.New(),
		Name:               "Apex Estate Counsel",
		SubscriptionStatus: "trialing",
	}
	cases := []domain.TrustCase{
		{Status: domain.CaseStatusActive},
		{Status: domain.CaseStatusCheckInDue},
		{Status: domain.CaseStatusDraft},
		{Status: domain.CaseStatusArchived},
	}

	summary := svc.Summary(firm, cases)
	if summary.BillingEnabled {
		t.Fatal("expected billing_enabled=false")
	}
	if summary.Mode != "beta_pilot" {
		t.Fatalf("mode=%s, want beta_pilot", summary.Mode)
	}
	if summary.ActiveBillableCases != 2 {
		t.Fatalf("active_billable_cases=%d, want 2", summary.ActiveBillableCases)
	}
	if summary.Plans[0].EstimatedTotalCents != 49800 {
		t.Fatalf("payg estimate=%d, want 49800", summary.Plans[0].EstimatedTotalCents)
	}
	if summary.Plans[1].EstimatedTotalCents != 39700 {
		t.Fatalf("pro estimate=%d, want 39700", summary.Plans[1].EstimatedTotalCents)
	}
	if !summary.Plans[1].Recommended {
		t.Fatal("expected Firm Pro recommended for 2 active cases")
	}
}

func TestFeatureFlagFailsClosed(t *testing.T) {
	svc := NewService(Config{Enabled: false})
	firm := domain.Firm{ID: uuid.New()}

	if _, err := svc.CreateCheckoutSession(context.Background(), firm, PlanPayAsYouGo, 1); !errors.Is(err, ErrBillingDisabled) {
		t.Fatalf("expected ErrBillingDisabled, got %v", err)
	}
	if _, err := svc.CreateCheckoutSession(context.Background(), firm, "bogus", 1); !errors.Is(err, ErrInvalidPlan) {
		t.Fatalf("expected ErrInvalidPlan, got %v", err)
	}
	if _, err := svc.CreatePortalSession(context.Background(), firm); !errors.Is(err, ErrBillingDisabled) {
		t.Fatalf("expected ErrBillingDisabled, got %v", err)
	}
	if _, err := svc.VerifyAndParseWebhook([]byte("{}"), "t=1,v1=abc"); !errors.Is(err, ErrWebhookUnconfigured) {
		t.Fatalf("expected ErrWebhookUnconfigured, got %v", err)
	}
}

func TestVerifyAndParseWebhook(t *testing.T) {
	secret := "whsec_test_secret_12345"
	svc := NewService(Config{Enabled: true, WebhookSecret: secret})
	firmID := uuid.New()
	payload := []byte(fmt.Sprintf(`{
		"id": "evt_test_1",
		"object": "event",
		"api_version": "2024-12-18.acacia",
		"type": "checkout.session.completed",
		"data": {
			"object": {
				"client_reference_id": "%s",
				"customer": "cus_test_999",
				"metadata": {"firm_id": "%s", "plan": "firm_pro"}
			}
		}
	}`, firmID.String(), firmID.String()))

	t.Run("rejects forged signature", func(t *testing.T) {
		if _, err := svc.VerifyAndParseWebhook(payload, "t=1700000000,v1=deadbeef"); !errors.Is(err, ErrInvalidWebhook) {
			t.Fatalf("expected ErrInvalidWebhook, got %v", err)
		}
	})

	t.Run("accepts valid HMAC signature", func(t *testing.T) {
		sig := signStripePayload(t, secret, payload, time.Now().UTC())
		upd, err := svc.VerifyAndParseWebhook(payload, sig)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !upd.ShouldApply {
			t.Fatal("expected ShouldApply=true")
		}
		if upd.FirmID != firmID {
			t.Fatalf("firmID=%s, want %s", upd.FirmID, firmID)
		}
		if upd.StripeCustomerID != "cus_test_999" {
			t.Fatalf("customer=%s, want cus_test_999", upd.StripeCustomerID)
		}
		if upd.SubscriptionStatus != "active" {
			t.Fatalf("status=%s, want active", upd.SubscriptionStatus)
		}
	})
}
