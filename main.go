package main

import (
	"fmt"
	"os"
)

// Version information (injected at build time via ldflags)
var (
	Version   = "dev"      // e.g., "v1.0.0"
	BuildDate = "unknown"  // e.g., "2024-01-15T10:30:00Z"
	GitCommit = "unknown"  // e.g., "a1b2c3d"
)

// Default configuration file path
// Can be overridden with the CLOUDFLARE_DDNS_CONFIG environment variable
const defaultConfigPath = "/etc/cloudflare-ddns/config.conf"

// main is the program's entry point
// In Go, every executable program must have a main function in the main package
func main() {
	// Execute main logic and capture exit code
	exitCode := run()
	os.Exit(exitCode)
}

// run contains the program's main logic
// It's separated from main() to facilitate future testing
// Returns exit code: 0=success, 1=validation error, 2=config error, 3=API error
func run() int {
	// Parse command-line arguments
	// os.Args is a slice (dynamic array) with all arguments
	// os.Args[0] is the program name, the rest are the arguments
	args := os.Args[1:] // Slice from index 1 onward (excludes program name)

	// Check if help was requested
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		printUsage()
		return 0
	}

	// Check for version flag
	if len(args) == 1 && (args[0] == "-v" || args[0] == "--version" || args[0] == "version") {
		fmt.Printf("cloudflare-ddns version %s\n", Version)
		fmt.Printf("Built: %s\n", BuildDate)
		fmt.Printf("Commit: %s\n", GitCommit)
		return 0
	}

	// Verify we have exactly 2 arguments
	if len(args) != 2 {
		fmt.Fprintf(os.Stderr, "Error: incorrect number of arguments\n\n")
		printUsage()
		return 1
	}

	domain := args[0]
	ip := args[1]

	// Validate domain format
	if err := ValidateDomain(domain); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	// Validate IP format
	if err := ValidateIP(ip); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	// Determine configuration file path
	// First try environment variable, if not set use default
	configPath := os.Getenv("CLOUDFLARE_DDNS_CONFIG")
	if configPath == "" {
		configPath = defaultConfigPath
	}

	// Load configuration
	config, err := LoadConfig(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config from %s:\n%v\n", configPath, err)
		return 2
	}

	// Look up domain in configuration
	domainConfig, exists := config.Domains[domain]
	if !exists {
		fmt.Fprintf(os.Stderr, "Error: domain '%s' is not configured\n", domain)
		fmt.Fprintf(os.Stderr, "\nAvailable domains:\n")
		// List configured domains to help the user
		for d := range config.Domains {
			fmt.Fprintf(os.Stderr, "  - %s\n", d)
		}
		return 2
	}

	// Update DNS record in Cloudflare
	fmt.Printf("Updating %s to %s...\n", domain, ip)
	if err := UpdateDNSRecord(domain, ip, domainConfig, config.APIToken); err != nil {
		fmt.Fprintf(os.Stderr, "Error updating DNS: %v\n", err)
		return 3
	}

	// Success
	fmt.Printf("✓ DNS updated successfully\n")
	fmt.Printf("  Domain: %s\n", domain)
	fmt.Printf("  IP: %s\n", ip)
	fmt.Printf("  TTL: %d seconds\n", domainConfig.TTL)
	fmt.Printf("  Proxied: %v\n", domainConfig.Proxied)

	return 0
}

// printUsage displays the help message
func printUsage() {
	fmt.Fprintf(os.Stderr, `cloudflare-ddns - Update Cloudflare DNS records
Version: %s (commit: %s, built: %s)

USAGE:
    cloudflare-ddns <domain> <ip>
    cloudflare-ddns --version
    cloudflare-ddns --help

ARGUMENTS:
    <domain>    Domain name to update (must be in configuration)
    <ip>        New IP address (IPv4)

EXAMPLES:
    cloudflare-ddns pepito.example.com 203.0.113.45
    cloudflare-ddns home.mydomain.com 198.51.100.10

CONFIGURATION:
    Config file should be at: /etc/cloudflare-ddns/config.conf
    Or specify custom path with: CLOUDFLARE_DDNS_CONFIG=/path/to/config.conf

    Configuration file format (INI):

        [global]
        api_token=your_cloudflare_token

        [pepito.example.com]
        zone_id=abc123def456
        record_id=xyz789uvw012
        ttl=120
        proxied=false

OPTIONS:
    -h, --help    Show this help

EXIT CODES:
    0    Success
    1    Validation error (invalid IP or domain)
    2    Configuration error (file not found or domain not configured)
    3    API error (failed to communicate with Cloudflare)
`, Version, GitCommit, BuildDate)
}
