package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Test successful DNS record update

func TestUpdateDNSRecord_Success(t *testing.T) {
	// Track request details
	var receivedMethod string
	var receivedAuth string
	var receivedContentType string
	var receivedBody updateRequest

	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Capture request details
		receivedMethod = r.Method
		receivedAuth = r.Header.Get("Authorization")
		receivedContentType = r.Header.Get("Content-Type")

		// Read and parse request body
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &receivedBody)

		// Send success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: true,
			Errors: []struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}{},
		})
	}))
	defer server.Close()

	// Test configuration
	cfg := DomainConfig{
		ZoneID:   "zone123",
		RecordID: "record456",
		TTL:      120,
		Proxied:  false,
	}

	// Call function with mock server
	err := updateDNSRecordImpl(server.URL, "example.com", "192.168.1.1", cfg, "test_token", server.Client())

	// Verify no error
	if err != nil {
		t.Errorf("updateDNSRecordImpl() error = %v, want nil", err)
	}

	// Verify request details
	if receivedMethod != "PUT" {
		t.Errorf("Method = %s, want PUT", receivedMethod)
	}

	if receivedAuth != "Bearer test_token" {
		t.Errorf("Authorization = %q, want %q", receivedAuth, "Bearer test_token")
	}

	if receivedContentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", receivedContentType)
	}

	// Verify request body
	if receivedBody.Type != "A" {
		t.Errorf("Type = %s, want A", receivedBody.Type)
	}

	if receivedBody.Name != "example.com" {
		t.Errorf("Name = %s, want example.com", receivedBody.Name)
	}

	if receivedBody.Content != "192.168.1.1" {
		t.Errorf("Content = %s, want 192.168.1.1", receivedBody.Content)
	}

	if receivedBody.TTL != 120 {
		t.Errorf("TTL = %d, want 120", receivedBody.TTL)
	}

	if receivedBody.Proxied != false {
		t.Errorf("Proxied = %v, want false", receivedBody.Proxied)
	}
}

func TestUpdateDNSRecord_WithProxied(t *testing.T) {
	var receivedBody updateRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		json.Unmarshal(body, &receivedBody)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: true,
		})
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      300,
		Proxied:  true, // Proxied enabled
	}

	err := updateDNSRecordImpl(server.URL, "vpn.example.com", "10.0.0.1", cfg, "token", server.Client())

	if err != nil {
		t.Errorf("updateDNSRecordImpl() error = %v, want nil", err)
	}

	if !receivedBody.Proxied {
		t.Errorf("Proxied = %v, want true", receivedBody.Proxied)
	}

	if receivedBody.TTL != 300 {
		t.Errorf("TTL = %d, want 300", receivedBody.TTL)
	}
}

func TestUpdateDNSRecord_URLConstruction(t *testing.T) {
	var receivedURL string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedURL = r.URL.Path

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: true,
		})
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "my_zone_id",
		RecordID: "my_record_id",
		TTL:      120,
		Proxied:  false,
	}

	err := updateDNSRecordImpl(server.URL, "test.com", "1.2.3.4", cfg, "token", server.Client())

	if err != nil {
		t.Errorf("updateDNSRecordImpl() error = %v, want nil", err)
	}

	expectedPath := "/zones/my_zone_id/dns_records/my_record_id"
	if receivedURL != expectedPath {
		t.Errorf("URL path = %q, want %q", receivedURL, expectedPath)
	}
}

// Test Cloudflare API errors

func TestUpdateDNSRecord_CloudflareError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: false,
			Errors: []struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}{
				{Code: 1003, Message: "Invalid API token"},
				{Code: 1004, Message: "Missing required field"},
			},
		})
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	err := updateDNSRecordImpl(server.URL, "example.com", "1.2.3.4", cfg, "bad_token", server.Client())

	if err == nil {
		t.Error("updateDNSRecordImpl() should return error when Cloudflare returns success:false")
	}

	// Verify error contains error details
	if !strings.Contains(err.Error(), "Cloudflare error") {
		t.Errorf("error should contain 'Cloudflare error', got: %v", err)
	}

	if !strings.Contains(err.Error(), "1003") {
		t.Errorf("error should contain error code 1003, got: %v", err)
	}

	if !strings.Contains(err.Error(), "Invalid API token") {
		t.Errorf("error should contain error message, got: %v", err)
	}
}

func TestUpdateDNSRecord_CloudflareErrorNoDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: false,
			Errors: []struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}{},
		})
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	err := updateDNSRecordImpl(server.URL, "example.com", "1.2.3.4", cfg, "token", server.Client())

	if err == nil {
		t.Error("updateDNSRecordImpl() should return error when success is false")
	}

	if !strings.Contains(err.Error(), "no error details") {
		t.Errorf("error should mention no error details, got: %v", err)
	}
}

// Test HTTP errors

func TestUpdateDNSRecord_AuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized) // 401
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: false,
			Errors: []struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			}{
				{Code: 10000, Message: "Authentication error"},
			},
		})
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	err := updateDNSRecordImpl(server.URL, "example.com", "1.2.3.4", cfg, "bad_token", server.Client())

	if err == nil {
		t.Error("updateDNSRecordImpl() should return error for 401 status")
	}

	// Should fail on status code check
	if !strings.Contains(err.Error(), "401") && !strings.Contains(err.Error(), "Authentication error") {
		t.Errorf("error should mention authentication issue, got: %v", err)
	}
}

func TestUpdateDNSRecord_UnexpectedStatusCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound) // 404
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: false,
		})
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	err := updateDNSRecordImpl(server.URL, "example.com", "1.2.3.4", cfg, "token", server.Client())

	if err == nil {
		t.Error("updateDNSRecordImpl() should return error for 404 status")
	}

	// Since success:false is checked before status code, expect the appropriate error
	if !strings.Contains(err.Error(), "failed") && !strings.Contains(err.Error(), "no error details") {
		t.Errorf("error should indicate operation failed, got: %v", err)
	}
}

func TestUpdateDNSRecord_StatusCodeWithSuccess(t *testing.T) {
	// Test when status code is bad but success=true
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError) // 500
		json.NewEncoder(w).Encode(cloudflareResponse{
			Success: true, // Success is true but status code is 500
		})
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	err := updateDNSRecordImpl(server.URL, "example.com", "1.2.3.4", cfg, "token", server.Client())

	if err == nil {
		t.Error("updateDNSRecordImpl() should return error for 500 status even with success:true")
	}

	if !strings.Contains(err.Error(), "500") || !strings.Contains(err.Error(), "unexpected") {
		t.Errorf("error should mention unexpected status code 500, got: %v", err)
	}
}

func TestUpdateDNSRecord_NetworkError(t *testing.T) {
	// Use invalid URL to trigger network error
	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	// Server that immediately closes connection
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Close connection immediately
		hj, ok := w.(http.Hijacker)
		if !ok {
			t.Fatal("webserver doesn't support hijacking")
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
	}))
	defer server.Close()

	err := updateDNSRecordImpl(server.URL, "example.com", "1.2.3.4", cfg, "token", server.Client())

	if err == nil {
		t.Error("updateDNSRecordImpl() should return error for network issues")
	}

	// Should contain error about connection
	errStr := err.Error()
	if !strings.Contains(errStr, "error") {
		t.Errorf("error should describe the network issue, got: %v", err)
	}
}

// Test response parsing errors

func TestUpdateDNSRecord_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// Send invalid JSON
		w.Write([]byte("this is not valid JSON {{{"))
	}))
	defer server.Close()

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	err := updateDNSRecordImpl(server.URL, "example.com", "1.2.3.4", cfg, "token", server.Client())

	if err == nil {
		t.Error("updateDNSRecordImpl() should return error for invalid JSON")
	}

	if !strings.Contains(err.Error(), "parsing JSON") {
		t.Errorf("error should mention JSON parsing, got: %v", err)
	}
}

// Test using the public API (without dependency injection)

func TestUpdateDNSRecord_PublicAPI(t *testing.T) {
	// This test verifies that the public UpdateDNSRecord function exists
	// and has the correct signature. We can't actually test it without
	// hitting the real Cloudflare API, but we can verify it compiles.

	cfg := DomainConfig{
		ZoneID:   "zone1",
		RecordID: "record1",
		TTL:      120,
		Proxied:  false,
	}

	// We expect this to fail since we're not providing valid credentials
	// or pointing to a real server, but it should compile and return an error
	err := UpdateDNSRecord("example.com", "1.2.3.4", cfg, "fake_token")

	// It should error (network error or Cloudflare error), not panic
	if err == nil {
		// If it somehow succeeds, that's unexpected but not a failure of the API
		t.Log("UpdateDNSRecord unexpectedly succeeded (maybe Cloudflare accepted fake credentials?)")
	}
}
