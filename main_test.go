package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// Mock config loader for testing
func mockConfigLoader(content map[string]DomainConfig, apiToken string, shouldFail bool) func(string) (*Config, error) {
	return func(path string) (*Config, error) {
		if shouldFail {
			return nil, fmt.Errorf("config file not found")
		}
		return &Config{
			APIToken: apiToken,
			Domains:  content,
		}, nil
	}
}

// Mock DNS updater for testing
func mockDNSUpdater(shouldFail bool, errorMsg string) func(string, string, DomainConfig, string) error {
	return func(domain, ip string, cfg DomainConfig, token string) error {
		if shouldFail {
			return fmt.Errorf("%s", errorMsg)
		}
		return nil
	}
}

// Test successful DNS update

func TestRunner_Success(t *testing.T) {
	var stdout, stderr bytes.Buffer

	domains := map[string]DomainConfig{
		"example.com": {
			ZoneID:   "zone123",
			RecordID: "record456",
			TTL:      120,
			Proxied:  false,
		},
	}

	runner := &Runner{
		Args:         []string{"example.com", "192.168.1.1"},
		ConfigPath:   "/fake/path/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(domains, "test_token", false),
		DNSUpdater:   mockDNSUpdater(false, ""),
		Version:      "test-version",
		BuildDate:    "2024-01-01",
		GitCommit:    "abc123",
	}

	exitCode := runner.Run()

	if exitCode != 0 {
		t.Errorf("Run() exitCode = %d, want 0", exitCode)
	}

	if !strings.Contains(stdout.String(), "DNS updated successfully") {
		t.Errorf("stdout should contain success message, got: %s", stdout.String())
	}

	if !strings.Contains(stdout.String(), "example.com") {
		t.Errorf("stdout should contain domain name, got: %s", stdout.String())
	}

	if !strings.Contains(stdout.String(), "192.168.1.1") {
		t.Errorf("stdout should contain IP address, got: %s", stdout.String())
	}

	if stderr.Len() > 0 {
		t.Errorf("stderr should be empty on success, got: %s", stderr.String())
	}
}

// Test validation errors (exit code 1)

func TestRunner_InvalidIP(t *testing.T) {
	var stdout, stderr bytes.Buffer

	runner := &Runner{
		Args:         []string{"example.com", "invalid-ip"},
		ConfigPath:   "/fake/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(nil, "", false),
		DNSUpdater:   mockDNSUpdater(false, ""),
		Version:      "test",
		BuildDate:    "test",
		GitCommit:    "test",
	}

	exitCode := runner.Run()

	if exitCode != 1 {
		t.Errorf("Run() exitCode = %d, want 1 (validation error)", exitCode)
	}

	if !strings.Contains(stderr.String(), "not a valid IP") {
		t.Errorf("stderr should mention invalid IP, got: %s", stderr.String())
	}
}

func TestRunner_InvalidDomain(t *testing.T) {
	var stdout, stderr bytes.Buffer

	runner := &Runner{
		Args:         []string{"nodot", "192.168.1.1"},
		ConfigPath:   "/fake/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(nil, "", false),
		DNSUpdater:   mockDNSUpdater(false, ""),
		Version:      "test",
		BuildDate:    "test",
		GitCommit:    "test",
	}

	exitCode := runner.Run()

	if exitCode != 1 {
		t.Errorf("Run() exitCode = %d, want 1 (validation error)", exitCode)
	}

	if !strings.Contains(stderr.String(), "must contain at least one dot") {
		t.Errorf("stderr should mention domain validation error, got: %s", stderr.String())
	}
}

func TestRunner_WrongArgumentCount(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"no arguments", []string{}},
		{"one argument", []string{"example.com"}},
		{"three arguments", []string{"example.com", "192.168.1.1", "extra"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			runner := &Runner{
				Args:         tt.args,
				ConfigPath:   "/fake/config.conf",
				Stdout:       &stdout,
				Stderr:       &stderr,
				ConfigLoader: mockConfigLoader(nil, "", false),
				DNSUpdater:   mockDNSUpdater(false, ""),
				Version:      "test",
				BuildDate:    "test",
				GitCommit:    "test",
			}

			exitCode := runner.Run()

			if exitCode != 1 {
				t.Errorf("Run() exitCode = %d, want 1 (validation error)", exitCode)
			}

			if !strings.Contains(stderr.String(), "incorrect number of arguments") {
				t.Errorf("stderr should mention incorrect arguments, got: %s", stderr.String())
			}

			// Should show usage
			if !strings.Contains(stderr.String(), "USAGE:") {
				t.Errorf("stderr should show usage, got: %s", stderr.String())
			}
		})
	}
}

// Test configuration errors (exit code 2)

func TestRunner_ConfigNotFound(t *testing.T) {
	var stdout, stderr bytes.Buffer

	runner := &Runner{
		Args:         []string{"example.com", "192.168.1.1"},
		ConfigPath:   "/nonexistent/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(nil, "", true), // Simulate config load failure
		DNSUpdater:   mockDNSUpdater(false, ""),
		Version:      "test",
		BuildDate:    "test",
		GitCommit:    "test",
	}

	exitCode := runner.Run()

	if exitCode != 2 {
		t.Errorf("Run() exitCode = %d, want 2 (config error)", exitCode)
	}

	if !strings.Contains(stderr.String(), "Error loading config") {
		t.Errorf("stderr should mention config loading error, got: %s", stderr.String())
	}
}

func TestRunner_DomainNotInConfig(t *testing.T) {
	var stdout, stderr bytes.Buffer

	domains := map[string]DomainConfig{
		"configured.com": {
			ZoneID:   "zone1",
			RecordID: "record1",
			TTL:      120,
			Proxied:  false,
		},
		"another.com": {
			ZoneID:   "zone2",
			RecordID: "record2",
			TTL:      300,
			Proxied:  true,
		},
	}

	runner := &Runner{
		Args:         []string{"notconfigured.com", "192.168.1.1"},
		ConfigPath:   "/fake/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(domains, "token", false),
		DNSUpdater:   mockDNSUpdater(false, ""),
		Version:      "test",
		BuildDate:    "test",
		GitCommit:    "test",
	}

	exitCode := runner.Run()

	if exitCode != 2 {
		t.Errorf("Run() exitCode = %d, want 2 (config error)", exitCode)
	}

	if !strings.Contains(stderr.String(), "not configured") {
		t.Errorf("stderr should mention domain not configured, got: %s", stderr.String())
	}

	if !strings.Contains(stderr.String(), "Available domains:") {
		t.Errorf("stderr should list available domains, got: %s", stderr.String())
	}

	// Should list the configured domains
	if !strings.Contains(stderr.String(), "configured.com") {
		t.Errorf("stderr should list configured.com, got: %s", stderr.String())
	}

	if !strings.Contains(stderr.String(), "another.com") {
		t.Errorf("stderr should list another.com, got: %s", stderr.String())
	}
}

// Test API errors (exit code 3)

func TestRunner_APIError(t *testing.T) {
	var stdout, stderr bytes.Buffer

	domains := map[string]DomainConfig{
		"example.com": {
			ZoneID:   "zone1",
			RecordID: "record1",
			TTL:      120,
			Proxied:  false,
		},
	}

	runner := &Runner{
		Args:         []string{"example.com", "192.168.1.1"},
		ConfigPath:   "/fake/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(domains, "token", false),
		DNSUpdater:   mockDNSUpdater(true, "API connection failed"),
		Version:      "test",
		BuildDate:    "test",
		GitCommit:    "test",
	}

	exitCode := runner.Run()

	if exitCode != 3 {
		t.Errorf("Run() exitCode = %d, want 3 (API error)", exitCode)
	}

	if !strings.Contains(stderr.String(), "Error updating DNS") {
		t.Errorf("stderr should mention DNS update error, got: %s", stderr.String())
	}

	if !strings.Contains(stderr.String(), "API connection failed") {
		t.Errorf("stderr should contain API error message, got: %s", stderr.String())
	}
}

// Test help and version flags

func TestRunner_HelpFlag(t *testing.T) {
	flags := []string{"-h", "--help", "help"}

	for _, flag := range flags {
		t.Run(flag, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			runner := &Runner{
				Args:         []string{flag},
				ConfigPath:   "/fake/config.conf",
				Stdout:       &stdout,
				Stderr:       &stderr,
				ConfigLoader: mockConfigLoader(nil, "", false),
				DNSUpdater:   mockDNSUpdater(false, ""),
				Version:      "v1.0.0",
				BuildDate:    "2024-01-01",
				GitCommit:    "abc123",
			}

			exitCode := runner.Run()

			if exitCode != 0 {
				t.Errorf("Run() exitCode = %d, want 0 for help", exitCode)
			}

			if !strings.Contains(stderr.String(), "USAGE:") {
				t.Errorf("stderr should show usage, got: %s", stderr.String())
			}

			if !strings.Contains(stderr.String(), "v1.0.0") {
				t.Errorf("stderr should show version, got: %s", stderr.String())
			}
		})
	}
}

func TestRunner_VersionFlag(t *testing.T) {
	flags := []string{"-v", "--version", "version"}

	for _, flag := range flags {
		t.Run(flag, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			runner := &Runner{
				Args:         []string{flag},
				ConfigPath:   "/fake/config.conf",
				Stdout:       &stdout,
				Stderr:       &stderr,
				ConfigLoader: mockConfigLoader(nil, "", false),
				DNSUpdater:   mockDNSUpdater(false, ""),
				Version:      "v1.2.3",
				BuildDate:    "2024-01-15",
				GitCommit:    "def456",
			}

			exitCode := runner.Run()

			if exitCode != 0 {
				t.Errorf("Run() exitCode = %d, want 0 for version", exitCode)
			}

			if !strings.Contains(stdout.String(), "v1.2.3") {
				t.Errorf("stdout should show version v1.2.3, got: %s", stdout.String())
			}

			if !strings.Contains(stdout.String(), "2024-01-15") {
				t.Errorf("stdout should show build date, got: %s", stdout.String())
			}

			if !strings.Contains(stdout.String(), "def456") {
				t.Errorf("stdout should show git commit, got: %s", stdout.String())
			}
		})
	}
}

// Test with different domain configurations

func TestRunner_WithProxiedDomain(t *testing.T) {
	var stdout, stderr bytes.Buffer

	domains := map[string]DomainConfig{
		"cdn.example.com": {
			ZoneID:   "zone1",
			RecordID: "record1",
			TTL:      300,
			Proxied:  true,
		},
	}

	runner := &Runner{
		Args:         []string{"cdn.example.com", "203.0.113.45"},
		ConfigPath:   "/fake/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(domains, "token", false),
		DNSUpdater:   mockDNSUpdater(false, ""),
		Version:      "test",
		BuildDate:    "test",
		GitCommit:    "test",
	}

	exitCode := runner.Run()

	if exitCode != 0 {
		t.Errorf("Run() exitCode = %d, want 0", exitCode)
	}

	if !strings.Contains(stdout.String(), "Proxied: true") {
		t.Errorf("stdout should show Proxied: true, got: %s", stdout.String())
	}

	if !strings.Contains(stdout.String(), "TTL: 300") {
		t.Errorf("stdout should show TTL: 300, got: %s", stdout.String())
	}
}

func TestRunner_WithCustomTTL(t *testing.T) {
	var stdout, stderr bytes.Buffer

	domains := map[string]DomainConfig{
		"test.com": {
			ZoneID:   "zone1",
			RecordID: "record1",
			TTL:      600,
			Proxied:  false,
		},
	}

	runner := &Runner{
		Args:         []string{"test.com", "10.0.0.1"},
		ConfigPath:   "/fake/config.conf",
		Stdout:       &stdout,
		Stderr:       &stderr,
		ConfigLoader: mockConfigLoader(domains, "token", false),
		DNSUpdater:   mockDNSUpdater(false, ""),
		Version:      "test",
		BuildDate:    "test",
		GitCommit:    "test",
	}

	exitCode := runner.Run()

	if exitCode != 0 {
		t.Errorf("Run() exitCode = %d, want 0", exitCode)
	}

	if !strings.Contains(stdout.String(), "TTL: 600") {
		t.Errorf("stdout should show custom TTL, got: %s", stdout.String())
	}
}
