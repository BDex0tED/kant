package ssrf

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/bdex0ted/kant/internal/domain"
)

var privateIPBlocks []*net.IPNet

func init() {
	for _, cidr := range []string{
		"127.0.0.0/8",    // IPv4 Loopback
		"10.0.0.0/8",     // RFC1918 Private
		"172.16.0.0/12",  // RFC1918 Private
		"192.168.0.0/16", // RFC1918 Private
		"169.254.0.0/16", // IPv4 Link-Local / Cloud Metadata (AWS/GCP/Azure)
		"0.0.0.0/8",      // Current network
		"::1/128",        // IPv6 Loopback
		"fc00::/7",       // IPv6 Unique Local Address
		"fe80::/10",      // IPv6 Link-Local
	} {
		_, block, err := net.ParseCIDR(cidr)
		if err == nil {
			privateIPBlocks = append(privateIPBlocks, block)
		}
	}
}

// Validator validates external target URLs against SSRF attack vectors.
type Validator struct {
	resolver *net.Resolver
}

// NewValidator returns a new SSRF Validator.
func NewValidator() *Validator {
	return &Validator{
		resolver: net.DefaultResolver,
	}
}

// ValidateURL checks if a target URL is safe to make outgoing HTTP requests to.
func (v *Validator) ValidateURL(ctx context.Context, targetURL string) (*url.URL, error) {
	parsed, err := url.Parse(targetURL)
	if err != nil {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidInput, "invalid URL format", err)
	}

	// 1. Enforce HTTPS or HTTP scheme
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, domain.NewDomainError(domain.ErrCodeSSRFForbidden, "only http and https schemes are permitted", nil)
	}

	hostname := parsed.Hostname()
	if hostname == "" {
		return nil, domain.NewDomainError(domain.ErrCodeInvalidInput, "url missing host component", nil)
	}

	// 2. Reject explicit localhost or metadata hostnames
	lowerHost := strings.ToLower(hostname)
	if lowerHost == "localhost" || strings.HasSuffix(lowerHost, ".local") || strings.HasSuffix(lowerHost, ".internal") {
		return nil, domain.ErrSSRFProtection
	}

	// 3. Resolve IP addresses of host
	ips, err := v.resolver.LookupIPAddr(ctx, hostname)
	if err != nil {
		return nil, domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("failed to resolve host %s", hostname), err)
	}

	if len(ips) == 0 {
		return nil, domain.NewDomainError(domain.ErrCodeNightscoutFailed, fmt.Sprintf("no IP addresses resolved for %s", hostname), nil)
	}

	// 4. Validate each resolved IP address against restricted private ranges
	for _, ip := range ips {
		if isPrivateOrForbiddenIP(ip.IP) {
			return nil, domain.ErrSSRFProtection
		}
	}

	return parsed, nil
}

func isPrivateOrForbiddenIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return true
	}

	for _, block := range privateIPBlocks {
		if block.Contains(ip) {
			return true
		}
	}
	return false
}
