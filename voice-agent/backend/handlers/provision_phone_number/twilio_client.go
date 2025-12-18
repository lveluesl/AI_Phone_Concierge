package provision_phone_number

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

// Wrap the Twilio API
type TwilioClient struct {
	accountSID string
	authToken  string
	httpClient *http.Client
}

// Create a new Twilio API client
func NewTwilioClient() (*TwilioClient, error) {
	accountSID, err := config.GetTwilioAccountSID()
	if err != nil {
		return nil, err
	}

	authToken, err := config.GetTwilioAuthToken()
	if err != nil {
		return nil, err
	}

	return &TwilioClient{
		accountSID: accountSID,
		authToken:  authToken,
		httpClient: &http.Client{},
	}, nil
}

// A phone number available for purchase
type AvailablePhoneNumber struct {
	PhoneNumber  string `json:"phone_number"`
	FriendlyName string `json:"friendly_name"`
}

// A purchased phone number
type PurchasedPhoneNumber struct {
	Sid         string `json:"sid"`
	PhoneNumber string `json:"phone_number"`
}

// Search for available phone numbers in a country
func (c *TwilioClient) SearchAvailableNumbers(ctx context.Context, countryCode string) ([]AvailablePhoneNumber, error) {
	baseURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/AvailablePhoneNumbers/%s/Local.json",
		c.accountSID, countryCode)
	
	req, err := http.NewRequestWithContext(ctx, "GET", baseURL+"?Limit=10", nil)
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

	var result struct {
		AvailablePhoneNumbers []AvailablePhoneNumber `json:"available_phone_numbers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return result.AvailablePhoneNumbers, nil
}

// Purchase a phone number from Twilio
func (c *TwilioClient) PurchasePhoneNumber(ctx context.Context, phoneNumber string, webhookURL string) (*PurchasedPhoneNumber, error) {
	baseURL := fmt.Sprintf("https://api.twilio.com/2010-04-01/Accounts/%s/IncomingPhoneNumbers.json",
		c.accountSID)

	data := url.Values{}
	data.Set("PhoneNumber", phoneNumber)
	data.Set("VoiceUrl", webhookURL)
	data.Set("VoiceMethod", "POST")
	data.Set("StatusCallback", webhookURL)
	data.Set("StatusCallbackMethod", "POST")

	req, err := http.NewRequestWithContext(ctx, "POST", baseURL, strings.NewReader(data.Encode()))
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

	var result PurchasedPhoneNumber
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &result, nil
}

