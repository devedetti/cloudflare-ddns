package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config represents the entire program configuration
// APIToken is the global Cloudflare API token
// Domains is a map where the key is the domain name (e.g., "pepito.example.com")
// and the value is the specific configuration for that domain
type Config struct {
	APIToken string
	Domains  map[string]DomainConfig
}

// DomainConfig contains the specific configuration for each domain
type DomainConfig struct {
	ZoneID   string // Cloudflare zone ID
	RecordID string // DNS record ID
	TTL      int    // Time To Live in seconds
	Proxied  bool   // Whether traffic goes through Cloudflare proxy
}

// LoadConfig reads and parses the INI configuration file
// Parameter: path - path to the configuration file
// Returns: *Config with parsed data, or error if it fails
func LoadConfig(path string) (*Config, error) {
	// Try to open the file
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("could not open config file: %w", err)
	}
	defer file.Close() // defer means "execute at the end of the function"

	// Create empty Config structure
	config := &Config{
		Domains: make(map[string]DomainConfig), // make() creates an empty map
	}

	// Variables to track which section we're in
	var currentSection string
	var currentDomain DomainConfig

	// bufio.Scanner reads the file line by line
	scanner := bufio.NewScanner(file)
	lineNumber := 0

	// Iterate over each line in the file
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text()) // TrimSpace removes leading/trailing whitespace

		// Ignore empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Detect if it's a section [name]
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			// If we had a previous domain section, save it
			if currentSection != "" && currentSection != "global" {
				config.Domains[currentSection] = currentDomain
			}

			// Extract section name (remove [ and ])
			currentSection = strings.TrimSpace(line[1 : len(line)-1])

			// If it's a domain section, create new empty config
			if currentSection != "global" {
				currentDomain = DomainConfig{
					TTL:     120,   // Default value
					Proxied: false, // Default value
				}
			}
			continue
		}

		// Parse key=value lines
		parts := strings.SplitN(line, "=", 2) // SplitN with 2 splits into max 2 parts
		if len(parts) != 2 {
			return nil, fmt.Errorf("line %d invalid (must be key=value): %s", lineNumber, line)
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Assign value according to current section
		if currentSection == "global" {
			// Global section
			switch key {
			case "api_token":
				config.APIToken = value
			default:
				return nil, fmt.Errorf("line %d: unknown key in [global]: %s", lineNumber, key)
			}
		} else {
			// Domain section
			switch key {
			case "zone_id":
				currentDomain.ZoneID = value
			case "record_id":
				currentDomain.RecordID = value
			case "ttl":
				// strconv.Atoi converts string to int
				ttl, err := strconv.Atoi(value)
				if err != nil {
					return nil, fmt.Errorf("line %d: ttl must be a number: %s", lineNumber, value)
				}
				currentDomain.TTL = ttl
			case "proxied":
				// Parse boolean value
				if value == "true" {
					currentDomain.Proxied = true
				} else if value == "false" {
					currentDomain.Proxied = false
				} else {
					return nil, fmt.Errorf("line %d: proxied must be 'true' or 'false': %s", lineNumber, value)
				}
			default:
				return nil, fmt.Errorf("line %d: unknown key in [%s]: %s", lineNumber, currentSection, key)
			}
		}
	}

	// Save the last domain section if it exists
	if currentSection != "" && currentSection != "global" {
		config.Domains[currentSection] = currentDomain
	}

	// Check if there was an error reading the file
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading file: %w", err)
	}

	// Validate we have at least the minimum required
	if config.APIToken == "" {
		return nil, fmt.Errorf("missing api_token in [global] section")
	}

	if len(config.Domains) == 0 {
		return nil, fmt.Errorf("no domains found in configuration")
	}

	// Validate each domain has required fields
	for domain, cfg := range config.Domains {
		if cfg.ZoneID == "" {
			return nil, fmt.Errorf("domain [%s]: missing zone_id", domain)
		}
		if cfg.RecordID == "" {
			return nil, fmt.Errorf("domain [%s]: missing record_id", domain)
		}
	}

	return config, nil
}
