package billing

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/marceltawamba/crypto-trust/apps/api/internal/domain"
	"github.com/stripe/stripe-go/v81"
	portalsession "github.com/stripe/stripe-go/v81/billingportal/session"
	checkoutsession "github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/stripe/stripe-go/v81/webhook"
)

const (
	PlanPayAsYouGo = "pay_as_you_go"
	PlanFirmPro    = "firm_pro"
)

var (
	ErrBillingDisabled     = errors.New("Stripe billing is disabled during beta pilot mode (BILLING_ENABLED=false)")
	ErrWebhookUnconfigured = errors.New("Stripe webhook verification secret is not configured")
	ErrNoStripeCustomer    = errors.New("firm does not have a Stripe customer record yet")
	ErrInvalidPlan         = errors.New("plan must be pay_as_you_go or firm_pro")
	ErrInvalidWebhook      = errors.New("invalid Stripe webhook signature or payload")
)

type Config struct {
	Enabled               bool
	SecretKey             string
	WebhookSecret         string
	PaygCasePriceID       string
	FirmProMonthlyPriceID string
	FirmProCasePriceID    string
	SuccessURL            string
	CancelURL             string
	PortalReturnURL       string
}

type Service struct {
	cfg Config
}

func NewService(cfg Config) *Service {
	if cfg.SuccessURL == "" {
		cfg.SuccessURL = "http://localhost:5173/?billing=success"
	}
	if cfg.CancelURL == "" {
		cfg.CancelURL = "http://localhost:5173/?billing=cancel"
	}
	if cfg.PortalReturnURL == "" {
		cfg.PortalReturnURL = "http://localhost:5173/?billing=portal"
	}
	return &Service{cfg: cfg}
}

func (s *Service) Enabled() bool {
	return s.cfg.Enabled && strings.TrimSpace(s.cfg.SecretKey) != ""
}

func (s *Service) Mode() string {
	if !s.Enabled() {
		return "beta_pilot"
	}
	if strings.HasPrefix(s.cfg.SecretKey, "sk_live_") {
		return "stripe_live"
	}
	return "stripe_test"
}

func CountActiveBillableCases(cases []domain.TrustCase) int {
	n := 0
	for _, tc := range cases {
		switch tc.Status {
		case domain.CaseStatusActive, domain.CaseStatusCheckInDue, domain.CaseStatusTriggered:
			n++
		}
	}
	return n
}

func Catalog(activeCaseCount int) []domain.BillingPlan {
	if activeCaseCount < 0 {
		activeCaseCount = 0
	}
	paygTotal := activeCaseCount * 24900
	proTotal := 9900 + activeCaseCount*14900

	return []domain.BillingPlan{
		{
			ID:                  PlanPayAsYouGo,
			Name:                "Pay-As-You-Go",
			MonthlyCents:        0,
			PerCaseCents:        24900,
			EstimatedTotalCents: paygTotal,
			Description:         "$0/mo base + $249 per active trust case. Ideal for occasional crypto estates.",
			Recommended:         activeCaseCount == 0,
		},
		{
			ID:                  PlanFirmPro,
			Name:                "Firm Pro",
			MonthlyCents:        9900,
			PerCaseCents:        14900,
			EstimatedTotalCents: proTotal,
			Description:         "$99/mo base + $149 per active trust case. Breaks even at 1+ active case.",
			Recommended:         activeCaseCount >= 1,
		},
	}
}

func (s *Service) Summary(firm domain.Firm, cases []domain.TrustCase) domain.BillingSummaryResponse {
	activeCount := CountActiveBillableCases(cases)
	hasCustomer := firm.StripeCustomerID != nil && strings.TrimSpace(*firm.StripeCustomerID) != ""
	return domain.BillingSummaryResponse{
		FirmID:              firm.ID,
		FirmName:            firm.Name,
		BillingEnabled:      s.Enabled(),
		Mode:                s.Mode(),
		SubscriptionStatus:  firm.SubscriptionStatus,
		HasStripeCustomer:   hasCustomer,
		ActiveBillableCases: activeCount,
		Plans:               Catalog(activeCount),
	}
}

func (s *Service) CreateCheckoutSession(ctx context.Context, firm domain.Firm, planID string, activeCaseCount int) (domain.CheckoutSessionResponse, error) {
	if planID != PlanPayAsYouGo && planID != PlanFirmPro {
		return domain.CheckoutSessionResponse{}, ErrInvalidPlan
	}
	if !s.Enabled() {
		return domain.CheckoutSessionResponse{}, ErrBillingDisabled
	}

	stripe.Key = s.cfg.SecretKey
	qty := int64(activeCaseCount)
	if qty < 1 {
		qty = 1
	}

	lineItems := make([]*stripe.CheckoutSessionLineItemParams, 0, 2)
	mode := stripe.CheckoutSessionModeSubscription

	switch planID {
	case PlanPayAsYouGo:
		mode = stripe.CheckoutSessionModePayment
		if s.cfg.PaygCasePriceID != "" {
			lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
				Price:    stripe.String(s.cfg.PaygCasePriceID),
				Quantity: stripe.Int64(qty),
			})
		} else {
			lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
				Quantity: stripe.Int64(qty),
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency:   stripe.String("usd"),
					UnitAmount: stripe.Int64(24900),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("Crypto Trust — Active Trust Case (Pay-As-You-Go)"),
					},
				},
			})
		}
	case PlanFirmPro:
		if s.cfg.FirmProMonthlyPriceID != "" {
			lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
				Price:    stripe.String(s.cfg.FirmProMonthlyPriceID),
				Quantity: stripe.Int64(1),
			})
		} else {
			lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
				Quantity: stripe.Int64(1),
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency:   stripe.String("usd"),
					UnitAmount: stripe.Int64(9900),
					Recurring: &stripe.CheckoutSessionLineItemPriceDataRecurringParams{
						Interval: stripe.String("month"),
					},
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("Crypto Trust — Firm Pro Base"),
					},
				},
			})
		}
		if s.cfg.FirmProCasePriceID != "" {
			lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
				Price:    stripe.String(s.cfg.FirmProCasePriceID),
				Quantity: stripe.Int64(qty),
			})
		} else {
			lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
				Quantity: stripe.Int64(qty),
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency:   stripe.String("usd"),
					UnitAmount: stripe.Int64(14900),
					Recurring: &stripe.CheckoutSessionLineItemPriceDataRecurringParams{
						Interval: stripe.String("month"),
					},
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("Crypto Trust — Active Trust Case (Firm Pro)"),
					},
				},
			})
		}
	}

	params := &stripe.CheckoutSessionParams{
		Mode:              stripe.String(string(mode)),
		SuccessURL:        stripe.String(s.cfg.SuccessURL),
		CancelURL:         stripe.String(s.cfg.CancelURL),
		ClientReferenceID: stripe.String(firm.ID.String()),
		LineItems:         lineItems,
		Metadata: map[string]string{
			"firm_id": firm.ID.String(),
			"plan":    planID,
		},
	}
	params.Context = ctx
	if firm.StripeCustomerID != nil && *firm.StripeCustomerID != "" {
		params.Customer = stripe.String(*firm.StripeCustomerID)
	}

	sess, err := checkoutsession.New(params)
	if err != nil {
		return domain.CheckoutSessionResponse{}, err
	}
	return domain.CheckoutSessionResponse{
		CheckoutURL: sess.URL,
		SessionID:   sess.ID,
		Plan:        planID,
	}, nil
}

func (s *Service) CreatePortalSession(ctx context.Context, firm domain.Firm) (domain.PortalSessionResponse, error) {
	if !s.Enabled() {
		return domain.PortalSessionResponse{}, ErrBillingDisabled
	}
	if firm.StripeCustomerID == nil || strings.TrimSpace(*firm.StripeCustomerID) == "" {
		return domain.PortalSessionResponse{}, ErrNoStripeCustomer
	}
	stripe.Key = s.cfg.SecretKey
	params := &stripe.BillingPortalSessionParams{
		Customer:  stripe.String(*firm.StripeCustomerID),
		ReturnURL: stripe.String(s.cfg.PortalReturnURL),
	}
	params.Context = ctx
	sess, err := portalsession.New(params)
	if err != nil {
		return domain.PortalSessionResponse{}, err
	}
	return domain.PortalSessionResponse{PortalURL: sess.URL}, nil
}

type WebhookUpdate struct {
	EventType          string
	FirmID             uuid.UUID
	StripeCustomerID   string
	SubscriptionStatus string
	ShouldApply        bool
}

func (s *Service) VerifyAndParseWebhook(payload []byte, sigHeader string) (WebhookUpdate, error) {
	if !s.cfg.Enabled || strings.TrimSpace(s.cfg.WebhookSecret) == "" {
		return WebhookUpdate{}, ErrWebhookUnconfigured
	}
	if strings.TrimSpace(sigHeader) == "" {
		return WebhookUpdate{}, ErrInvalidWebhook
	}
	event, err := webhook.ConstructEvent(payload, sigHeader, s.cfg.WebhookSecret)
	if err != nil {
		return WebhookUpdate{}, ErrInvalidWebhook
	}

	update := WebhookUpdate{EventType: string(event.Type)}
	var rawObj struct {
		ClientReferenceID string            `json:"client_reference_id"`
		Customer          string            `json:"customer"`
		Status            string            `json:"status"`
		Metadata          map[string]string `json:"metadata"`
	}
	if err := json.Unmarshal(event.Data.Raw, &rawObj); err != nil {
		return WebhookUpdate{}, ErrInvalidWebhook
	}

	firmIDStr := rawObj.ClientReferenceID
	if firmIDStr == "" && rawObj.Metadata != nil {
		firmIDStr = rawObj.Metadata["firm_id"]
	}
	if firmIDStr != "" {
		if parsed, err := uuid.Parse(firmIDStr); err == nil {
			update.FirmID = parsed
		}
	}
	update.StripeCustomerID = rawObj.Customer

	switch event.Type {
	case "checkout.session.completed":
		update.SubscriptionStatus = "active"
		update.ShouldApply = update.FirmID != uuid.Nil
	case "customer.subscription.updated":
		switch rawObj.Status {
		case "active", "trialing":
			update.SubscriptionStatus = "active"
		case "past_due", "unpaid":
			update.SubscriptionStatus = "past_due"
		case "canceled", "incomplete_expired":
			update.SubscriptionStatus = "canceled"
		}
		update.ShouldApply = update.FirmID != uuid.Nil && update.SubscriptionStatus != ""
	case "customer.subscription.deleted":
		update.SubscriptionStatus = "canceled"
		update.ShouldApply = update.FirmID != uuid.Nil
	case "invoice.payment_failed":
		update.SubscriptionStatus = "past_due"
		update.ShouldApply = update.FirmID != uuid.Nil
	default:
		update.ShouldApply = false
	}

	return update, nil
}
