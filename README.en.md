# cloudflare-ddns

[![Tests](https://github.com/devedetti/cloudflare-ddns/actions/workflows/test.yml/badge.svg)](https://github.com/devedetti/cloudflare-ddns/actions/workflows/test.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/devedetti/cloudflare-ddns)](https://goreportcard.com/report/github.com/devedetti/cloudflare-ddns)
[![Release](https://img.shields.io/github/v/release/devedetti/cloudflare-ddns)](https://github.com/devedetti/cloudflare-ddns/releases/latest)
[![Go Version](https://img.shields.io/badge/go-1.25-00ADD8?logo=go)](https://go.dev/)

**[Versión en Español](README.md)**

Command-line tool to update Cloudflare DNS records. Supports multiple domains and subdomains with external configuration.

## Features

- Supports multiple domains/subdomains (even in different Cloudflare zones)
- External configuration in simple INI format
- Static binary (no dependencies) ideal for Alpine Linux
- IP validation (IPv4)
- Clear error messages

## Installation

### Option 1: Download pre-compiled binary (Recommended)

Download the binary for your architecture from the [releases page](https://github.com/devedetti/cloudflare-ddns/releases/latest):

**Linux AMD64:**
```bash
curl -LO https://github.com/devedetti/cloudflare-ddns/releases/latest/download/cloudflare-ddns-linux-amd64
chmod +x cloudflare-ddns-linux-amd64
sudo mv cloudflare-ddns-linux-amd64 /usr/local/bin/cloudflare-ddns
```

**Linux ARM64 (Raspberry Pi, ARM servers):**
```bash
curl -LO https://github.com/devedetti/cloudflare-ddns/releases/latest/download/cloudflare-ddns-linux-arm64
chmod +x cloudflare-ddns-linux-arm64
sudo mv cloudflare-ddns-linux-arm64 /usr/local/bin/cloudflare-ddns
```

**Verify installation:**
```bash
cloudflare-ddns --version
cloudflare-ddns --help
```

**Verify checksum (optional but recommended):**
```bash
curl -LO https://github.com/devedetti/cloudflare-ddns/releases/latest/download/cloudflare-ddns-linux-amd64.sha256
sha256sum -c cloudflare-ddns-linux-amd64.sha256
```

### Option 2: Build from source

```bash
# Clone the repository
git clone https://github.com/devedetti/cloudflare-ddns.git
cd cloudflare-ddns

# Build using Makefile
make build-static

# Install
sudo make install
```

## Configuration

### 1. Create configuration directory

```bash
sudo mkdir -p /etc/cloudflare-ddns
```

### 2. Create configuration file

```bash
sudo nano /etc/cloudflare-ddns/config.conf
```

Use INI format (see [examples/config.conf.example](examples/config.conf.example) for complete example):

```ini
[global]
api_token=your_cloudflare_token

[pepito.example.com]
zone_id=abc123def456
record_id=xyz789uvw012
ttl=120
proxied=false

[vpn.otherdomain.com]
zone_id=def456ghi789
record_id=uvw012xyz345
ttl=300
proxied=true
```

### 3. Secure the configuration file

```bash
sudo chmod 600 /etc/cloudflare-ddns/config.conf
```

### Getting Cloudflare credentials

#### API Token
1. Go to https://dash.cloudflare.com/profile/api-tokens
2. Create token with permission: **Zone.DNS (Edit)**
3. Copy the token to the configuration file

#### Zone ID
1. Go to https://dash.cloudflare.com
2. Select your domain
3. On the Overview page, right column, copy the "Zone ID"

#### Record ID
Option via API (easier):
```bash
curl -X GET "https://api.cloudflare.com/client/v4/zones/{zone_id}/dns_records" \
     -H "Authorization: Bearer {api_token}" \
     -H "Content-Type: application/json" | jq
```

Find the record you want to update and copy its `id`.

## Usage

### Basic syntax

```bash
cloudflare-ddns <domain> <ip>
```

### Examples

```bash
# Update a subdomain to a specific IP
cloudflare-ddns pepito.example.com 203.0.113.45

# Update with current public IP
cloudflare-ddns home.example.com $(curl -s ifconfig.me)

# Use from a script
#!/bin/sh
IP=$(curl -s ifconfig.me)
cloudflare-ddns vpn.mydomain.com "$IP"
```

### Use custom configuration

By default looks for `/etc/cloudflare-ddns/config.conf`, but you can specify another location:

```bash
CLOUDFLARE_DDNS_CONFIG=/path/to/custom/config.conf cloudflare-ddns domain.com 1.2.3.4
```

### Show help

```bash
cloudflare-ddns --help
```

## Exit Codes

- `0` - Success
- `1` - Validation error (invalid IP or domain)
- `2` - Configuration error (file not found or domain not configured)
- `3` - API error (failed to communicate with Cloudflare)

Useful for scripts:

```bash
if cloudflare-ddns home.example.com "$IP"; then
    echo "DNS updated successfully"
else
    echo "Error updating DNS (code $?)"
fi
```

## Cron Integration

Example script to automatically update every 5 minutes:

```bash
# /usr/local/bin/update-ddns.sh
#!/bin/sh
IP=$(curl -s ifconfig.me)
/usr/local/bin/cloudflare-ddns home.example.com "$IP"
```

Crontab:
```bash
# Update every 5 minutes
*/5 * * * * /usr/local/bin/update-ddns.sh >> /var/log/ddns.log 2>&1
```

## Troubleshooting

### Error: "could not open config file"
- Verify `/etc/cloudflare-ddns/config.conf` exists
- Check permissions: `ls -l /etc/cloudflare-ddns/config.conf`
- Or specify path with `CLOUDFLARE_DDNS_CONFIG=...`

### Error: "domain 'X' is not configured"
- Verify the domain is in `config.conf`
- Names are case-sensitive: `Example.com` ≠ `example.com`
- See the list of available domains in the error message

### Error: "'X' is not a valid IP address"
- Verify the IP has valid format
- Valid IPv4 example: `203.0.113.45`

### API error "Authentication error" or "Invalid token"
- Verify the API token is correct
- Verify the token has **Zone.DNS (Edit)** permissions
- The token may have expired

### Error: "missing zone_id" or "missing record_id"
- Verify each domain section has `zone_id` and `record_id`
- See [Getting Cloudflare credentials](#getting-cloudflare-credentials)

## License

[MIT](LICENSE)
