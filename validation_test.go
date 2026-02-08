package main

import (
	"testing"
)

func TestValidateIP(t *testing.T) {
	tests := []struct {
		name    string
		ip      string
		wantErr bool
	}{
		// Valid IPv4 addresses
		{"valid IPv4 private", "192.168.1.1", false},
		{"valid IPv4 local", "10.0.0.1", false},
		{"valid IPv4 public", "203.0.113.45", false},
		{"valid IPv4 max", "255.255.255.255", false},
		{"valid IPv4 min", "0.0.0.0", false},
		{"valid IPv4 localhost", "127.0.0.1", false},

		// Valid IPv6 addresses (net.ParseIP also accepts IPv6)
		{"valid IPv6 full", "2001:0db8:85a3:0000:0000:8a2e:0370:7334", false},
		{"valid IPv6 compressed", "2001:db8::1", false},
		{"valid IPv6 localhost", "::1", false},
		{"valid IPv6 loopback", "::ffff:192.0.2.1", false},

		// Invalid addresses
		{"empty string", "", true},
		{"invalid octets out of range", "256.1.1.1", true},
		{"invalid incomplete", "192.168.1", true},
		{"invalid non-numeric", "abc.def.ghi.jkl", true},
		{"invalid too many octets", "192.168.1.1.1", true},
		{"invalid text", "not-an-ip", true},
		{"invalid with spaces", "192.168. 1.1", true},
		{"invalid partial", "192.168", true},
		{"invalid letters in octets", "192.168.1.a", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateIP(tt.ip)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateIP(%q) error = %v, wantErr %v", tt.ip, err, tt.wantErr)
			}
		})
	}
}

func TestValidateDomain(t *testing.T) {
	tests := []struct {
		name    string
		domain  string
		wantErr bool
		errMsg  string // keyword that should be in error message
	}{
		// Valid domains
		{"valid simple domain", "example.com", false, ""},
		{"valid subdomain", "subdomain.example.com", false, ""},
		{"valid deep subdomain", "deep.sub.domain.example.com", false, ""},
		{"valid with hyphen", "test-hyphen.com", false, ""},
		{"valid with numbers", "123.example.com", false, ""},
		{"valid numeric subdomain", "sub123.example.com", false, ""},
		{"valid long TLD", "example.technology", false, ""},
		{"valid short domain", "a.b", false, ""},

		// Invalid domains - empty
		{"invalid empty", "", true, "cannot be empty"},

		// Invalid domains - no dot
		{"invalid no dot", "nodot", true, "must contain at least one dot"},
		{"invalid single word", "localhost", true, "must contain at least one dot"},

		// Invalid domains - starts/ends with dot
		{"invalid starts with dot", ".example.com", true, "cannot start or end"},
		{"invalid ends with dot", "example.com.", true, "cannot start or end"},
		{"invalid both dots", ".example.com.", true, "cannot start or end"},

		// Invalid domains - consecutive dots
		{"invalid consecutive dots", "example..com", true, "consecutive dots"},
		{"invalid triple dots", "example...com", true, "consecutive dots"},
		{"invalid dots in middle", "sub..domain.com", true, "consecutive dots"},

		// Invalid domains - spaces
		{"invalid space in middle", "exam ple.com", true, "cannot contain spaces"},
		{"invalid leading space", " example.com", true, "cannot contain spaces"},
		{"invalid trailing space", "example.com ", true, "cannot contain spaces"},
		{"invalid space in subdomain", "sub domain.example.com", true, "cannot contain spaces"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateDomain(tt.domain)

			// Check if error occurred as expected
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateDomain(%q) error = %v, wantErr %v", tt.domain, err, tt.wantErr)
				return
			}

			// If we expect an error, verify it contains the expected message
			if tt.wantErr && err != nil && tt.errMsg != "" {
				if !contains(err.Error(), tt.errMsg) {
					t.Errorf("ValidateDomain(%q) error = %q, should contain %q", tt.domain, err.Error(), tt.errMsg)
				}
			}
		})
	}
}

// contains checks if a string contains a substring (case-insensitive helper)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && (s[:len(substr)] == substr || contains(s[1:], substr))))
}
