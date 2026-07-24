package nightscout

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/bdex0ted/kant/internal/domain"
	"github.com/bdex0ted/kant/internal/pkg/ssrf"
	"go.uber.org/zap"
)

// Client implements domain.NightscoutClient for communicating with remote Nightscout instances.
type Client struct {
	httpClient *http.Client
	validator  *ssrf.Validator
	logger     *zap.Logger
}

// NewClient initializes a resilient Nightscout HTTP client.
func NewClient(validator *ssrf.Validator, logger *zap.Logger) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		validator: validator,
		logger:    logger,
	}
}

// computeAPISecretHash computes SHA-1 hash of Nightscout API secret required for header auth.
func computeAPISecretHash(apiSecret string) string {
	h := sha1.New()
	h.Write([]byte(apiSecret))
	return hex.EncodeToString(h.Sum(nil))
}

func (c *Client) prepareRequest(ctx context.Context, method, rawURL, apiSecret string, body io.Reader) (*http.Request, error) {
	// 1. SSRF Validation
	parsedURL, err := c.validator.ValidateURL(ctx, rawURL)
	if err != nil {
		return nil, fmt.Errorf("nightscout SSRF validation error: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, parsedURL.String(), body)
	if err != nil {
		return nil, fmt.Errorf("failed to create http request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	// Nightscout supports api-secret SHA-1 hash header
	if apiSecret != "" {
		hash := computeAPISecretHash(apiSecret)
		req.Header.Set("api-secret", hash)
	}

	return req, nil
}

// executeWithRetry executes an HTTP request with exponential backoff for transient errors (429, 500, 502, 503, 504).
func (c *Client) executeWithRetry(req *http.Request) (*http.Response, error) {
	maxAttempts := 3
	backoff := 500 * time.Millisecond

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		resp, err := c.httpClient.Do(req)
		if err == nil {
			if resp.StatusCode < 500 && resp.StatusCode != http.StatusTooManyRequests {
				return resp, nil
			}
			// Transient server or rate limit error
			resp.Body.Close()
			lastErr = fmt.Errorf("nightscout returned HTTP status %d", resp.StatusCode)
		} else {
			lastErr = err
		}

		if attempt < maxAttempts {
			time.Sleep(backoff)
			backoff *= 2
		}
	}

	return nil, domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("request failed after %d attempts", maxAttempts), lastErr)
}

func (c *Client) ValidateConnection(ctx context.Context, rawURL, apiSecret string) error {
	endpoint := strings.TrimRight(rawURL, "/") + "/api/v1/status.json"
	req, err := c.prepareRequest(ctx, http.MethodGet, endpoint, apiSecret, nil)
	if err != nil {
		return err
	}

	resp, err := c.executeWithRetry(req)
	if err != nil {
		return domain.NewDomainError(domain.ErrCodeNightscoutFailed, "unable to connect to Nightscout server", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return domain.ErrNightscoutAuthFailed
	}
	if resp.StatusCode != http.StatusOK {
		return domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("nightscout status returned HTTP %d", resp.StatusCode), nil)
	}

	return nil
}

func (c *Client) FetchEntries(ctx context.Context, rawURL, apiSecret string, count int) ([]domain.NightscoutEntry, error) {
	if count <= 0 {
		count = 10
	}
	endpoint := fmt.Sprintf("%s/api/v1/entries.json?count=%d", strings.TrimRight(rawURL, "/"), count)
	req, err := c.prepareRequest(ctx, http.MethodGet, endpoint, apiSecret, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.executeWithRetry(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("failed to fetch entries, status %d", resp.StatusCode), nil)
	}

	var entries []domain.NightscoutEntry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("failed to decode entries JSON: %w", err)
	}

	return entries, nil
}

func (c *Client) FetchTreatments(ctx context.Context, rawURL, apiSecret string, count int) ([]domain.NightscoutTreatment, error) {
	if count <= 0 {
		count = 10
	}
	endpoint := fmt.Sprintf("%s/api/v1/treatments.json?count=%d", strings.TrimRight(rawURL, "/"), count)
	req, err := c.prepareRequest(ctx, http.MethodGet, endpoint, apiSecret, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.executeWithRetry(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("failed to fetch treatments, status %d", resp.StatusCode), nil)
	}

	var treatments []domain.NightscoutTreatment
	if err := json.NewDecoder(resp.Body).Decode(&treatments); err != nil {
		return nil, fmt.Errorf("failed to decode treatments JSON: %w", err)
	}

	return treatments, nil
}

func (c *Client) FetchProfile(ctx context.Context, rawURL, apiSecret string) (*domain.NightscoutProfile, error) {
	endpoint := strings.TrimRight(rawURL, "/") + "/api/v1/profile.json"
	req, err := c.prepareRequest(ctx, http.MethodGet, endpoint, apiSecret, nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.executeWithRetry(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("failed to fetch profile, status %d", resp.StatusCode), nil)
	}

	var profiles []domain.NightscoutProfile
	if err := json.NewDecoder(resp.Body).Decode(&profiles); err != nil {
		return nil, fmt.Errorf("failed to decode profile JSON: %w", err)
	}

	if len(profiles) == 0 {
		return nil, domain.NewDomainError(domain.ErrCodeNotFound, "no active Nightscout profile found", nil)
	}

	return &profiles[0], nil
}

func (c *Client) CreateTreatment(ctx context.Context, rawURL, apiSecret string, treatment *domain.NightscoutTreatment) error {
	endpoint := strings.TrimRight(rawURL, "/") + "/api/v1/treatments.json"

	payload, err := json.Marshal(treatment)
	if err != nil {
		return fmt.Errorf("failed to marshal treatment payload: %w", err)
	}

	req, err := c.prepareRequest(ctx, http.MethodPost, endpoint, apiSecret, bytes.NewReader(payload))
	if err != nil {
		return err
	}

	resp, err := c.executeWithRetry(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("failed to create treatment, status %d", resp.StatusCode), nil)
	}

	return nil
}
