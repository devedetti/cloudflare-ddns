package main

import (
	"fmt"
	"io"
	"os"
)

// Version information (injected at build time via ldflags)
var (
	Version   = "dev"     // e.g., "v1.0.0"
	BuildDate = "unknown" // e.g., "2024-01-15T10:30:00Z"
	GitCommit = "unknown" // e.g., "a1b2c3d"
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

// Runner encapsulates the program's dependencies for testability
type Runner struct {
	Args         []string                                         // Command-line arguments
	ConfigPath   string                                           // Path to config file
	Stdout       io.Writer                                        // Standard output
	Stderr       io.Writer                                        // Standard error
	ConfigLoader func(string) (*Config, error)                    // Function to load config
	DNSUpdater   func(string, string, DomainConfig, string) error // Function to update DNS
	Version      string                                           // Version string
	BuildDate    string                                           // Build date
	GitCommit    string                                           // Git commit hash
}

// Run executes the main program logic with injected dependencies
// Returns exit code: 0=success, 1=validation error, 2=config error, 3=API error
func (r *Runner) Run() int {
	// Check if help was requested
	if len(r.Args) == 1 && (r.Args[0] == "-h" || r.Args[0] == "--help" || r.Args[0] == "help") {
		r.printUsage()
		return 0
	}

	// Check for version flag
	if len(r.Args) == 1 && (r.Args[0] == "-v" || r.Args[0] == "--version" || r.Args[0] == "version") {
		fmt.Fprintf(r.Stdout, "cloudflare-ddns version %s\n", r.Version)
		fmt.Fprintf(r.Stdout, "Built: %s\n", r.BuildDate)
		fmt.Fprintf(r.Stdout, "Commit: %s\n", r.GitCommit)
		return 0
	}

	// Verify we have exactly 2 arguments
	if len(r.Args) != 2 {
		fmt.Fprintf(r.Stderr, "Error: incorrect number of arguments\n\n")
		r.printUsage()
		return 1
	}

	domain := r.Args[0]
	ip := r.Args[1]

	// Validate domain format
	if err := ValidateDomain(domain); err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	// Validate IP format
	if err := ValidateIP(ip); err != nil {
		fmt.Fprintf(r.Stderr, "Error: %v\n", err)
		return 1
	}

	// Load configuration
	config, err := r.ConfigLoader(r.ConfigPath)
	if err != nil {
		fmt.Fprintf(r.Stderr, "Error loading config from %s:\n%v\n", r.ConfigPath, err)
		return 2
	}

	// Look up domain in configuration
	domainConfig, exists := config.Domains[domain]
	if !exists {
		fmt.Fprintf(r.Stderr, "Error: domain '%s' is not configured\n", domain)
		fmt.Fprintf(r.Stderr, "\nAvailable domains:\n")
		// List configured domains to help the user
		for d := range config.Domains {
			fmt.Fprintf(r.Stderr, "  - %s\n", d)
		}
		return 2
	}

	// Update DNS record in Cloudflare
	fmt.Fprintf(r.Stdout, "Updating %s to %s...\n", domain, ip)
	if err := r.DNSUpdater(domain, ip, domainConfig, config.APIToken); err != nil {
		fmt.Fprintf(r.Stderr, "Error updating DNS: %v\n", err)
		return 3
	}

	// Success
	fmt.Fprintf(r.Stdout, "✓ DNS updated successfully\n")
	fmt.Fprintf(r.Stdout, "  Domain: %s\n", domain)
	fmt.Fprintf(r.Stdout, "  IP: %s\n", ip)
	fmt.Fprintf(r.Stdout, "  TTL: %d seconds\n", domainConfig.TTL)
	fmt.Fprintf(r.Stdout, "  Proxied: %v\n", domainConfig.Proxied)

	return 0
}

// printUsage displays the help message for the Runner
func (r *Runner) printUsage() {
	fmt.Fprintf(r.Stderr, `cloudflare-ddns - Update Cloudflare DNS records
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
`, r.Version, r.GitCommit, r.BuildDate)
}

// run contains the program's main logic
// It's separated from main() to facilitate testing
// Returns exit code: 0=success, 1=validation error, 2=config error, 3=API error
func run() int {
	// Determine configuration file path
	configPath := os.Getenv("CLOUDFLARE_DDNS_CONFIG")
	if configPath == "" {
		configPath = defaultConfigPath
	}

	// Create runner with real dependencies
	runner := &Runner{
		Args:         os.Args[1:],
		ConfigPath:   configPath,
		Stdout:       os.Stdout,
		Stderr:       os.Stderr,
		ConfigLoader: LoadConfig,
		DNSUpdater:   UpdateDNSRecord,
		Version:      Version,
		BuildDate:    BuildDate,
		GitCommit:    GitCommit,
	}

	return runner.Run()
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
