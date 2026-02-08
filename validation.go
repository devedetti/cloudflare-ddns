package main

import (
	"fmt"
	"net"
	"strings"
)

// ValidateIP checks that the string is a valid IP address (IPv4 or IPv6)
// Parameter: ip - string with the supposed IP address
// Returns: error if not valid, nil if valid
func ValidateIP(ip string) error {
	// net.ParseIP tries to parse the string as IP
	// Returns nil if it's not valid
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("'%s' is not a valid IP address", ip)
	}
	return nil // nil means "no error" in Go
}

// ValidateDomain does a basic validation of the domain format
// Not exhaustive but catches common errors
// Parameter: domain - string with the domain name
// Returns: error if format seems invalid, nil if it seems valid
func ValidateDomain(domain string) error {
	// Domain cannot be empty
	if domain == "" {
		return fmt.Errorf("domain cannot be empty")
	}

	// Domain must contain at least one dot (e.g., example.com)
	if !strings.Contains(domain, ".") {
		return fmt.Errorf("'%s' does not look like a valid domain (must contain at least one dot)", domain)
	}

	// Domain cannot start or end with a dot
	if strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return fmt.Errorf("'%s' cannot start or end with a dot", domain)
	}

	// Domain cannot contain spaces
	if strings.Contains(domain, " ") {
		return fmt.Errorf("'%s' cannot contain spaces", domain)
	}

	// Additional basic validations
	if strings.Contains(domain, "..") {
		return fmt.Errorf("'%s' cannot contain consecutive dots", domain)
	}

	return nil
}
