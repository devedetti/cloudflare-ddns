package main

import (
	"os"
	"strings"
	"testing"
)

// createTempConfig creates a temporary config file with given content
// and returns its path. The file is automatically cleaned up after the test.
func createTempConfig(t *testing.T, content string) string {
	t.Helper()

	tmpfile, err := os.CreateTemp("", "config-*.conf")
	if err != nil {
		t.Fatal(err)
	}
	defer tmpfile.Close()

	if _, err := tmpfile.WriteString(content); err != nil {
		t.Fatal(err)
	}

	// Clean up after test
	t.Cleanup(func() {
		os.Remove(tmpfile.Name())
	})

	return tmpfile.Name()
}

// Test valid configurations

func TestLoadConfig_ValidSingleDomain(t *testing.T) {
	content := `[global]
api_token=test_token_123

[example.com]
zone_id=zone_abc
record_id=record_xyz
`
	path := createTempConfig(t, content)

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if config.APIToken != "test_token_123" {
		t.Errorf("APIToken = %q, want %q", config.APIToken, "test_token_123")
	}

	if len(config.Domains) != 1 {
		t.Errorf("len(Domains) = %d, want 1", len(config.Domains))
	}

	domain, exists := config.Domains["example.com"]
	if !exists {
		t.Fatal("domain 'example.com' not found")
	}

	if domain.ZoneID != "zone_abc" {
		t.Errorf("ZoneID = %q, want %q", domain.ZoneID, "zone_abc")
	}

	if domain.RecordID != "record_xyz" {
		t.Errorf("RecordID = %q, want %q", domain.RecordID, "record_xyz")
	}

	// Test defaults
	if domain.TTL != 120 {
		t.Errorf("TTL = %d, want 120 (default)", domain.TTL)
	}

	if domain.Proxied != false {
		t.Errorf("Proxied = %v, want false (default)", domain.Proxied)
	}
}

func TestLoadConfig_ValidMultipleDomains(t *testing.T) {
	content := `[global]
api_token=multi_token

[example.com]
zone_id=zone1
record_id=record1

[subdomain.example.org]
zone_id=zone2
record_id=record2
ttl=300

[vpn.otherdomain.net]
zone_id=zone3
record_id=record3
proxied=true
`
	path := createTempConfig(t, content)

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	if len(config.Domains) != 3 {
		t.Errorf("len(Domains) = %d, want 3", len(config.Domains))
	}

	// Verify first domain
	d1 := config.Domains["example.com"]
	if d1.ZoneID != "zone1" || d1.RecordID != "record1" {
		t.Errorf("domain 'example.com' not configured correctly")
	}

	// Verify second domain with custom TTL
	d2 := config.Domains["subdomain.example.org"]
	if d2.TTL != 300 {
		t.Errorf("TTL for subdomain.example.org = %d, want 300", d2.TTL)
	}

	// Verify third domain with proxied=true
	d3 := config.Domains["vpn.otherdomain.net"]
	if !d3.Proxied {
		t.Errorf("Proxied for vpn.otherdomain.net = %v, want true", d3.Proxied)
	}
}

func TestLoadConfig_WithCustomValues(t *testing.T) {
	content := `[global]
api_token=custom_token

[test.com]
zone_id=zone_test
record_id=record_test
ttl=600
proxied=true
`
	path := createTempConfig(t, content)

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	domain := config.Domains["test.com"]
	if domain.TTL != 600 {
		t.Errorf("TTL = %d, want 600", domain.TTL)
	}

	if !domain.Proxied {
		t.Errorf("Proxied = %v, want true", domain.Proxied)
	}
}

func TestLoadConfig_WithComments(t *testing.T) {
	content := `# This is a comment
[global]
# Another comment
api_token=token_with_comments

# Domain section
[example.com]
zone_id=zone_comment  # inline comments are not supported but this tests key extraction
record_id=record_comment

# Empty lines should be ignored

[another.com]
zone_id=zone2
record_id=record2
`
	path := createTempConfig(t, content)

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	// Should have parsed both domains despite comments
	if len(config.Domains) != 2 {
		t.Errorf("len(Domains) = %d, want 2", len(config.Domains))
	}
}

func TestLoadConfig_WhitespaceHandling(t *testing.T) {
	content := `[global]
  api_token  =  token_with_spaces

[ example.com ]
  zone_id = zone_spaces
record_id=record_spaces
`
	path := createTempConfig(t, content)

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	// Whitespace should be trimmed
	if config.APIToken != "token_with_spaces" {
		t.Errorf("APIToken = %q, want %q (whitespace should be trimmed)", config.APIToken, "token_with_spaces")
	}

	domain := config.Domains["example.com"]
	if domain.ZoneID != "zone_spaces" {
		t.Errorf("ZoneID = %q, want %q", domain.ZoneID, "zone_spaces")
	}
}

// Test invalid configurations

func TestLoadConfig_FileNotFound(t *testing.T) {
	_, err := LoadConfig("/nonexistent/path/to/config.conf")
	if err == nil {
		t.Error("LoadConfig() should return error for non-existent file")
	}

	if !strings.Contains(err.Error(), "could not open") {
		t.Errorf("error should mention 'could not open', got: %v", err)
	}
}

func TestLoadConfig_MissingAPIToken(t *testing.T) {
	content := `[example.com]
zone_id=zone1
record_id=record1
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error when api_token is missing")
	}

	if !strings.Contains(err.Error(), "missing api_token") {
		t.Errorf("error should mention 'missing api_token', got: %v", err)
	}
}

func TestLoadConfig_NoDomains(t *testing.T) {
	content := `[global]
api_token=token_only
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error when no domains are configured")
	}

	if !strings.Contains(err.Error(), "no domains found") {
		t.Errorf("error should mention 'no domains found', got: %v", err)
	}
}

func TestLoadConfig_MissingZoneID(t *testing.T) {
	content := `[global]
api_token=token123

[example.com]
record_id=record1
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error when zone_id is missing")
	}

	if !strings.Contains(err.Error(), "missing zone_id") {
		t.Errorf("error should mention 'missing zone_id', got: %v", err)
	}

	if !strings.Contains(err.Error(), "example.com") {
		t.Errorf("error should mention the domain name 'example.com', got: %v", err)
	}
}

func TestLoadConfig_MissingRecordID(t *testing.T) {
	content := `[global]
api_token=token123

[example.com]
zone_id=zone1
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error when record_id is missing")
	}

	if !strings.Contains(err.Error(), "missing record_id") {
		t.Errorf("error should mention 'missing record_id', got: %v", err)
	}
}

func TestLoadConfig_InvalidTTL(t *testing.T) {
	content := `[global]
api_token=token123

[example.com]
zone_id=zone1
record_id=record1
ttl=not-a-number
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error when ttl is not a number")
	}

	if !strings.Contains(err.Error(), "ttl must be a number") {
		t.Errorf("error should mention 'ttl must be a number', got: %v", err)
	}
}

func TestLoadConfig_InvalidProxied(t *testing.T) {
	content := `[global]
api_token=token123

[example.com]
zone_id=zone1
record_id=record1
proxied=maybe
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error when proxied is not 'true' or 'false'")
	}

	if !strings.Contains(err.Error(), "proxied must be") {
		t.Errorf("error should mention proxied validation, got: %v", err)
	}
}

func TestLoadConfig_InvalidKeyValueFormat(t *testing.T) {
	content := `[global]
api_token=token123
invalid_line_without_equals

[example.com]
zone_id=zone1
record_id=record1
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error for invalid key=value format")
	}

	if !strings.Contains(err.Error(), "invalid") || !strings.Contains(err.Error(), "key=value") {
		t.Errorf("error should mention invalid key=value format, got: %v", err)
	}
}

func TestLoadConfig_UnknownKeyInGlobal(t *testing.T) {
	content := `[global]
api_token=token123
unknown_key=value

[example.com]
zone_id=zone1
record_id=record1
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error for unknown key in [global]")
	}

	if !strings.Contains(err.Error(), "unknown key") {
		t.Errorf("error should mention 'unknown key', got: %v", err)
	}
}

func TestLoadConfig_UnknownKeyInDomain(t *testing.T) {
	content := `[global]
api_token=token123

[example.com]
zone_id=zone1
record_id=record1
invalid_domain_key=value
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error for unknown key in domain section")
	}

	if !strings.Contains(err.Error(), "unknown key") {
		t.Errorf("error should mention 'unknown key', got: %v", err)
	}
}

func TestLoadConfig_ProxiedFalseExplicit(t *testing.T) {
	content := `[global]
api_token=token123

[example.com]
zone_id=zone1
record_id=record1
proxied=false
`
	path := createTempConfig(t, content)

	config, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}

	domain := config.Domains["example.com"]
	if domain.Proxied != false {
		t.Errorf("Proxied = %v, want false (explicitly set)", domain.Proxied)
	}
}

func TestLoadConfig_EmptyValues(t *testing.T) {
	content := `[global]
api_token=token123

[example.com]
zone_id=
record_id=record1
`
	path := createTempConfig(t, content)

	_, err := LoadConfig(path)
	if err == nil {
		t.Error("LoadConfig() should return error when zone_id is empty string")
	}

	if !strings.Contains(err.Error(), "missing zone_id") {
		t.Errorf("error should mention 'missing zone_id', got: %v", err)
	}
}
