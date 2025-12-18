package create_pro_subscription

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"sf1/voice-agent/backend/config"
)

// Wrap the Stripe API
type StripeClient struct {
	secretKey  string
	httpClient *http.Client
}

// Create a new Stripe API client
func NewStripeClient() (*StripeClient, error) {
	secretKey, err := config.GetStripeSecretKey()
	if err != nil {
		return nil, err
	}

	return &StripeClient{
		secretKey:  secretKey,
		httpClient: &http.Client{},
	}, nil
}

// A Stripe checkout session
type CheckoutSession struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}

// CreateProCheckoutSession creates a Stripe checkout session for PRO subscription
func (c *StripeClient) CreateProCheckoutSession(ctx context.Context, userID string, userEmail string, planType string) (*CheckoutSession, error) {
	priceID, err := config.GetStripeProPriceID(planType)
	if err != nil {
		return nil, fmt.Errorf("failed to get PRO price ID: %w", err)
	}

	successURL := config.GetStripeBusinessSuccessURL()
	cancelURL := config.GetStripeBusinessCancelURL()

	data := url.Values{}
	data.Set("mode", "subscription")
	data.Set("customer_email", userEmail)
	data.Set("success_url", successURL)
	data.Set("cancel_url", cancelURL)
	data.Set("line_items[0][price]", priceID)
	data.Set("line_items[0][quantity]", "1")
	data.Set("locale", "en") // Force English language
	data.Set("metadata[userId]", userID)
	data.Set("metadata[subscriptionType]", "PRO")
	data.Set("subscription_data[metadata][userId]", userID)
	data.Set("subscription_data[metadata][subscriptionType]", "PRO")

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.stripe.com/v1/checkout/sessions", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.secretKey, "")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create checkout session: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("stripe API error: %s, body: %s", resp.Status, string(body))
	}

	var session CheckoutSession
	if err := json.NewDecoder(resp.Body).Decode(&session); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &session, nil
}
