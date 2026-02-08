package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// updateRequest represents the JSON we send to Cloudflare
// The `json:"..."` tags tell Go how to convert fields to JSON
type updateRequest struct {
	Type    string `json:"type"`    // DNS record type (e.g., "A", "AAAA", "CNAME")
	Name    string `json:"name"`    // Domain name
	Content string `json:"content"` // The content (the IP in our case)
	TTL     int    `json:"ttl"`     // Time To Live in seconds
	Proxied bool   `json:"proxied"` // Whether it goes through Cloudflare proxy
}

// cloudflareResponse represents the response from Cloudflare API
// We only parse the fields we're interested in
type cloudflareResponse struct {
	Success bool `json:"success"` // Whether the operation was successful
	Errors  []struct {
		Code    int    `json:"code"`    // Error code
		Message string `json:"message"` // Error message
	} `json:"errors"` // Array of errors (if any)
}

const defaultCloudflareAPI = "https://api.cloudflare.com/client/v4"

// UpdateDNSRecord updates a DNS record in Cloudflare
// Parameters:
//   - domain: name of the domain to update
//   - ip: new IP address
//   - cfg: domain configuration (zone_id, record_id, etc)
//   - apiToken: Cloudflare authentication token
//
// Returns: error if it fails, nil if successful
func UpdateDNSRecord(domain, ip string, cfg DomainConfig, apiToken string) error {
	return updateDNSRecordImpl(defaultCloudflareAPI, domain, ip, cfg, apiToken, nil)
}

// updateDNSRecordImpl is the internal implementation that allows dependency injection for testing
// Parameters:
//   - baseURL: base URL for the Cloudflare API (allows pointing to test server)
//   - domain: name of the domain to update
//   - ip: new IP address
//   - cfg: domain configuration (zone_id, record_id, etc)
//   - apiToken: Cloudflare authentication token
//   - client: HTTP client to use (if nil, creates a default one)
//
// Returns: error if it fails, nil if successful
func updateDNSRecordImpl(baseURL, domain, ip string, cfg DomainConfig, apiToken string, client *http.Client) error {
	// If no client provided, create default one
	if client == nil {
		client = &http.Client{
			Timeout: 10 * time.Second,
		}
	}

	// Build the Cloudflare endpoint URL
	// %s is a placeholder that gets replaced with values
	url := fmt.Sprintf(
		"%s/zones/%s/dns_records/%s",
		baseURL,
		cfg.ZoneID,
		cfg.RecordID,
	)

	// Create the request structure
	reqData := updateRequest{
		Type:    "A",         // Type A record (IPv4)
		Name:    domain,      // Domain name
		Content: ip,          // The new IP
		TTL:     cfg.TTL,     // TTL from config
		Proxied: cfg.Proxied, // Proxied from config
	}

	// Convert structure to JSON
	// json.Marshal converts a Go structure to JSON bytes
	jsonData, err := json.Marshal(reqData)
	if err != nil {
		return fmt.Errorf("error creating JSON: %w", err)
	}

	// Create the HTTP request
	// bytes.NewBuffer converts JSON bytes into a Reader that http.NewRequest can read
	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %w", err)
	}

	// Add required headers
	req.Header.Set("Authorization", "Bearer "+apiToken) // Authentication
	req.Header.Set("Content-Type", "application/json")  // Content type

	// Send the request
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error connecting to Cloudflare: %w", err)
	}
	defer resp.Body.Close() // Ensure we close the body on exit

	// Read the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %w", err)
	}

	// Parse the JSON response
	var cfResp cloudflareResponse
	if err := json.Unmarshal(body, &cfResp); err != nil {
		return fmt.Errorf("error parsing JSON response: %w", err)
	}

	// Check if it was successful
	if !cfResp.Success {
		// If there are errors, build a message with all of them
		if len(cfResp.Errors) > 0 {
			errMsg := "Cloudflare error:"
			for _, e := range cfResp.Errors {
				errMsg += fmt.Sprintf("\n  - [%d] %s", e.Code, e.Message)
			}
			return fmt.Errorf("%s", errMsg)
		}
		return fmt.Errorf("operation failed but no error details received")
	}

	// Check the HTTP response code
	// 200 = OK, any other 2xx code is also acceptable
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected HTTP response code: %d", resp.StatusCode)
	}

	return nil // Success
}
