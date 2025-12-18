package twilio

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

// Client wraps minimal Twilio REST operations used by voice agent flows.
type Client struct {
	accountSID string
	authToken  string
	httpClient *http.Client
}

// New creates a new Twilio API client using env-configured credentials.
func New() (*Client, error) {
	sid, err := config.GetTwilioAccountSID()
	if err != nil {
		return nil, err
	}
	token, err := config.GetTwilioAuthToken()
	if err != nil {
		return nil, err
	}
	return &Client{accountSID: sid, authToken: token, httpClient: &http.Client{}}, nil
}

type AvailablePhoneNumber struct {
	PhoneNumber  string `json:"phone_number"`
	FriendlyName string `json:"friendly_name"`
}

type PurchasedPhoneNumber struct {
	Sid         string `json:"sid"`
	PhoneNumber string `json:"phone_number"`
}

// SearchAvailableNumbers looks up local phone numbers by country code.
func (c *Client) SearchAvailableNumbers(ctx context.Context, countryCode string) ([]AvailablePhoneNumber, error) {
	base := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/AvailablePhoneNumbers/%s/Local.json", c.accountSID, countryCode)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?Limit=10", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.SetBasicAuth(c.accountSID, c.authToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to search numbers: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("twilio API error: %s, body: %s", resp.Status, string(body))
	}
	var out struct {
		AvailablePhoneNumbers []AvailablePhoneNumber `json:"available_phone_numbers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return out.AvailablePhoneNumbers, nil
}

// PurchasePhoneNumber buys a number and configures webhook URLs.
func (c *Client) PurchasePhoneNumber(ctx context.Context, phoneNumber, webhookURL string) (*PurchasedPhoneNumber, error) {
	base := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/IncomingPhoneNumbers.json", c.accountSID)
	data := url.Values{}
	data.Set("PhoneNumber", phoneNumber)
	data.Set("VoiceUrl", webhookURL)
	data.Set("VoiceMethod", http.MethodPost)
	data.Set("StatusCallback", webhookURL)
	data.Set("StatusCallbackMethod", http.MethodPost)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(c.accountSID, c.authToken)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to purchase number: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("twilio API error: %s, body: %s", resp.Status, string(body))
	}
	var out PurchasedPhoneNumber
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	return &out, nil
}
