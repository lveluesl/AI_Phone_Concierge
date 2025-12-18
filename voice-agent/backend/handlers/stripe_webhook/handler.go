package stripe_webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"sf1/api/httpmw"
	vahttpmw "sf1/voice-agent/backend/httpmw"
	Agent "sf1/voice-agent/backend/models"
)

// HandleStripeWebhook handles Stripe webhook events for voice agent subscriptions
func HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("[stripe_webhook] failed to read body: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Verify webhook signature
	if err := vahttpmw.VerifyStripeWebhookSignature(r, body); err != nil {
		log.Printf("[stripe_webhook] signature verification failed: %v", err)
		w.WriteHeader(http.StatusUnauthorized)
		return
	}

	// Parse event
	var event StripeEvent
	if err := json.Unmarshal(body, &event); err != nil {
		log.Printf("[stripe_webhook] failed to parse event: %v", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	log.Printf("[stripe_webhook] received event: %s (id: %s)", event.Type, event.ID)

	// Get store from context (set by middleware)
	store := httpmw.StoreFromContext(r.Context())
	if store == nil {
		log.Printf("[stripe_webhook] store not available")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	agStore := Agent.NewStore(store.Database())
	ctx := r.Context()

	// Handle different event types
	switch event.Type {
	case "checkout.session.completed":
		if err := handleCheckoutSessionCompleted(ctx, agStore, event.Data.Object); err != nil {
			log.Printf("[stripe_webhook] failed to handle checkout.session.completed: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

	case "customer.subscription.updated":
		if err := handleSubscriptionUpdated(ctx, agStore, event.Data.Object); err != nil {
			log.Printf("[stripe_webhook] failed to handle customer.subscription.updated: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

	case "customer.subscription.deleted":
		if err := handleSubscriptionDeleted(ctx, agStore, event.Data.Object); err != nil {
			log.Printf("[stripe_webhook] failed to handle customer.subscription.deleted: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

	case "invoice.paid":
		if err := handleInvoicePaid(ctx, agStore, event.Data.Object); err != nil {
			log.Printf("[stripe_webhook] failed to handle invoice.paid: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

	case "invoice.payment_failed":
		log.Printf("[stripe_webhook] invoice payment failed (id: %s)", event.ID)
		// Optionally handle payment failures (e.g., send notification, mark as expired)

	default:
		log.Printf("[stripe_webhook] unhandled event type: %s", event.Type)
	}

	// Always return 200 to acknowledge receipt
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"received": true}`))
}

// StripeEvent represents a Stripe webhook event
type StripeEvent struct {
	ID   string          `json:"id"`
	Type string          `json:"type"`
	Data StripeEventData `json:"data"`
}

type StripeEventData struct {
	Object json.RawMessage `json:"object"`
}

// StripeCheckoutSession represents a Stripe checkout session
type StripeCheckoutSession struct {
	ID               string            `json:"id"`
	Customer         string            `json:"customer"`
	CustomerEmail    string            `json:"customer_email"`
	Subscription     string            `json:"subscription"`
	PaymentStatus    string            `json:"payment_status"`
	Metadata         map[string]string `json:"metadata"`
	SubscriptionData *struct {
		Metadata map[string]string `json:"metadata"`
	} `json:"subscription_data"`
}

// StripeSubscription represents a Stripe subscription
type StripeSubscription struct {
	ID       string            `json:"id"`
	Status   string            `json:"status"`
	Customer string            `json:"customer"`
	Metadata map[string]string `json:"metadata"`
}

// StripeInvoice represents a Stripe invoice
type StripeInvoice struct {
	ID           string `json:"id"`
	Subscription string `json:"subscription"`
	Customer     string `json:"customer"`
	Paid         bool   `json:"paid"`
}

// handleCheckoutSessionCompleted activates a voice agent subscription when checkout is completed
func handleCheckoutSessionCompleted(ctx context.Context, s *Agent.Store, sessionJSON json.RawMessage) error {
	var session StripeCheckoutSession
	if err := json.Unmarshal(sessionJSON, &session); err != nil {
		return fmt.Errorf("failed to parse checkout session: %w", err)
	}

	// Only process if payment was successful
	if session.PaymentStatus != "paid" {
		log.Printf("[stripe_webhook] checkout session not paid: %s", session.ID)
		return nil
	}

	// Extract userId from metadata
	userId := ""
	if session.Metadata != nil {
		userId = session.Metadata["userId"]
	}
	if userId == "" && session.SubscriptionData != nil && session.SubscriptionData.Metadata != nil {
		userId = session.SubscriptionData.Metadata["userId"]
	}

	if userId == "" {
		return fmt.Errorf("userId not found in checkout session metadata")
	}

	// Check if subscription already exists
	existing, _ := Agent.GetActiveVoiceAgentSubscriptionByUserID(ctx, s, userId)
	if existing != nil {
		log.Printf("[stripe_webhook] subscription already exists for user %s", userId)
		// Update existing subscription
		update := map[string]interface{}{
			"stripeSubscriptionId": session.Subscription,
			"status":               "ACTIVE",
		}
		return Agent.UpdateVoiceAgentSubscriptionByUserID(ctx, s, userId, update)
	}

	// Create new subscription
	subscription := &Agent.VoiceAgentSubscription{
		UserID:               userId,
		StripeSubscriptionID: &session.Subscription,
		Status:               "ACTIVE",
		BaseMonthlyFee:       0.25, // $0.25/month
		UsageRate:            0.02, // $0.02 per minute
	}

	_, err := Agent.CreateVoiceAgentSubscription(ctx, s, subscription)
	if err != nil {
		return fmt.Errorf("failed to create subscription: %w", err)
	}

	log.Printf("[stripe_webhook] ✅ activated subscription for user %s (stripe: %s)", userId, session.Subscription)
	return nil
}

// handleSubscriptionUpdated updates subscription status when Stripe subscription changes
func handleSubscriptionUpdated(ctx context.Context, s *Agent.Store, subJSON json.RawMessage) error {
	var sub StripeSubscription
	if err := json.Unmarshal(subJSON, &sub); err != nil {
		return fmt.Errorf("failed to parse subscription: %w", err)
	}

	// Find subscription by Stripe subscription ID
	// Note: We need to query by stripeSubscriptionId, which requires a helper function
	// For now, we'll update by finding the user from metadata
	userId := ""
	if sub.Metadata != nil {
		userId = sub.Metadata["userId"]
	}

	if userId == "" {
		log.Printf("[stripe_webhook] userId not found in subscription metadata")
		return nil
	}

	// Map Stripe status to our status
	status := "ACTIVE"
	if sub.Status == "canceled" || sub.Status == "unpaid" {
		status = "CANCELLED"
	} else if sub.Status == "past_due" || sub.Status == "incomplete_expired" {
		status = "EXPIRED"
	}

	update := map[string]interface{}{
		"status": status,
	}
	if err := Agent.UpdateVoiceAgentSubscriptionByUserID(ctx, s, userId, update); err != nil {
		return fmt.Errorf("failed to update subscription: %w", err)
	}

	log.Printf("[stripe_webhook] ✅ updated subscription for user %s to status %s", userId, status)
	return nil
}

// handleSubscriptionDeleted cancels subscription when Stripe subscription is deleted
func handleSubscriptionDeleted(ctx context.Context, s *Agent.Store, subJSON json.RawMessage) error {
	var sub StripeSubscription
	if err := json.Unmarshal(subJSON, &sub); err != nil {
		return fmt.Errorf("failed to parse subscription: %w", err)
	}

	userId := ""
	if sub.Metadata != nil {
		userId = sub.Metadata["userId"]
	}

	if userId == "" {
		log.Printf("[stripe_webhook] userId not found in subscription metadata")
		return nil
	}

	update := map[string]interface{}{
		"status": "CANCELLED",
	}
	if err := Agent.UpdateVoiceAgentSubscriptionByUserID(ctx, s, userId, update); err != nil {
		return fmt.Errorf("failed to cancel subscription: %w", err)
	}

	log.Printf("[stripe_webhook] ✅ cancelled subscription for user %s", userId)
	return nil
}

// handleInvoicePaid confirms subscription is still active when invoice is paid
func handleInvoicePaid(ctx context.Context, s *Agent.Store, invoiceJSON json.RawMessage) error {
	var invoice StripeInvoice
	if err := json.Unmarshal(invoiceJSON, &invoice); err != nil {
		return fmt.Errorf("failed to parse invoice: %w", err)
	}

	if !invoice.Paid || invoice.Subscription == "" {
		return nil
	}

	// Find subscription by Stripe subscription ID and ensure it's ACTIVE
	// This is a renewal confirmation
	log.Printf("[stripe_webhook] invoice paid for subscription %s", invoice.Subscription)
	// Note: We would need a helper to find by stripeSubscriptionId to update here
	// For now, the subscription.updated event should handle status changes

	return nil
}
