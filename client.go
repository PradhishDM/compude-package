package namecheap

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	APIUser    string
	APIKey     string
	UserName   string
	ClientIP   string
	Sandbox    bool
	MaxRetries int
	Timeout    time.Duration
}

type Client struct {
	apiUser    string
	apiKey     string
	userName   string
	clientIP   string
	baseURL    string
	maxRetries int
	http       *http.Client

	Domains         *DomainsService
	DomainsDNS      *DomainsDNSService
	DomainsNS       *DomainsNSService
	DomainsTransfer *DomainsTransferService
	SSL             *SSLService
	Users           *UsersService
	UsersAddress    *UsersAddressService
	DomainPrivacy   *DomainPrivacyService
}

func NewClient(cfg Config) (*Client, error) {
	if cfg.APIUser == "" || cfg.APIKey == "" || cfg.UserName == "" || cfg.ClientIP == "" {
		return nil, errors.New("namecheap: all config fields are required")
	}

	baseURL := "https://api.namecheap.com/xml.response"
	if cfg.Sandbox {
		baseURL = "https://api.sandbox.namecheap.com/xml.response"
	}

	maxRetries := cfg.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	c := &Client{
		apiUser:    cfg.APIUser,
		apiKey:     cfg.APIKey,
		userName:   cfg.UserName,
		clientIP:   cfg.ClientIP,
		baseURL:    baseURL,
		maxRetries: maxRetries,
		http: &http.Client{
			Timeout: timeout,
		},
	}

	c.Domains = &DomainsService{client: c}
	c.DomainsDNS = &DomainsDNSService{client: c}
	c.DomainsNS = &DomainsNSService{client: c}
	c.DomainsTransfer = &DomainsTransferService{client: c}
	c.SSL = &SSLService{client: c}
	c.Users = &UsersService{client: c}
	c.UsersAddress = &UsersAddressService{client: c}
	c.DomainPrivacy = &DomainPrivacyService{client: c}

	return c, nil
}

func (c *Client) do(ctx context.Context, command string, params url.Values, v interface{}) error {
	if params == nil {
		params = url.Values{}
	}

	params.Set("ApiUser", c.apiUser)
	params.Set("ApiKey", c.apiKey)
	if !strings.EqualFold(command, "namecheap.users.resetpassword") {
		params.Set("UserName", c.userName)
	}
	params.Set("ClientIp", c.clientIP)
	params.Set("Command", command)

	fullURL := c.baseURL + "?" + params.Encode()

	var lastErr error
	var resp *http.Response

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoff):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
		if err != nil {
			return fmt.Errorf("namecheap: failed to create request: %w", err)
		}

		resp, err = c.http.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("namecheap: request failed: %w", err)
			continue
		}

		if resp.StatusCode == http.StatusOK {
			lastErr = nil
			break // Success
		}

		resp.Body.Close()

		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("namecheap: unexpected status code: %d", resp.StatusCode)
			continue
		}

		return fmt.Errorf("namecheap: unexpected status code: %d", resp.StatusCode)
	}

	if lastErr != nil {
		return lastErr
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("namecheap: failed to read response body: %w", err)
	}

	if v != nil {
		if err := xml.Unmarshal(body, v); err != nil {
			return fmt.Errorf("namecheap: failed to decode xml: %w", err)
		}
		if ec, ok := v.(ErrorContainer); ok {
			errs := ec.GetErrors()
			if len(errs) > 0 {
				return &APIErrorResponse{
					Errors: errs,
				}
			}
		}
	} else {
		var apiResp APIResponse
		if err := xml.Unmarshal(body, &apiResp); err != nil {
			return fmt.Errorf("namecheap: failed to decode xml: %w", err)
		}
		if len(apiResp.Errors) > 0 {
			return &APIErrorResponse{
				Errors: apiResp.Errors,
			}
		}
	}

	return nil
}
