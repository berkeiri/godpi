package doh

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// DNSResponse represents the JSON response format from DoH providers.
type DNSResponse struct {
	Status   int           `json:"Status"`
	TC       bool          `json:"TC"`
	RD       bool          `json:"RD"`
	RA       bool          `json:"RA"`
	AD       bool          `json:"AD"`
	CD       bool          `json:"CD"`
	Question []DNSQuestion `json:"Question"`
	Answer   []DNSAnswer   `json:"Answer"`
}

type DNSQuestion struct {
	Name string `json:"name"`
	Type int    `json:"type"`
}

type DNSAnswer struct {
	Name string `json:"name"`
	Type int    `json:"type"`
	TTL  int    `json:"TTL"`
	Data string `json:"data"`
}

type cacheEntry struct {
	ips       []string
	expiresAt time.Time
}

// Resolver provides DNS resolution over HTTPS with caching.
type Resolver struct {
	upstreamURL string
	httpClient  *http.Client
	cache       map[string]cacheEntry
	mu          sync.RWMutex
	enabled     bool
}

// NewResolver creates a new DoH resolver.
func NewResolver(upstream string, enabled bool) *Resolver {
	if upstream == "" {
		upstream = "https://1.1.1.1/dns-query"
	}

	// Custom transport with fast timeouts and HTTP/2
	tr := &http.Transport{
		Proxy:                 nil, // Never use system proxy for DoH itself
		MaxIdleConns:          50,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   5 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
	}

	return &Resolver{
		upstreamURL: upstream,
		httpClient: &http.Client{
			Transport: tr,
			Timeout:   6 * time.Second,
		},
		cache:   make(map[string]cacheEntry),
		enabled: enabled,
	}
}

// Resolve returns an IP address for the given hostname.
func (r *Resolver) Resolve(ctx context.Context, host string) (string, error) {
	// If it's already an IP address, return directly
	if net.ParseIP(host) != nil {
		return host, nil
	}

	// If DoH is disabled, use standard OS resolver
	if !r.enabled {
		ips, err := net.LookupHost(host)
		if err != nil || len(ips) == 0 {
			return "", fmt.Errorf("standard dns failed for %s: %w", host, err)
		}
		return ips[0], nil
	}

	// Check cache
	r.mu.RLock()
	entry, found := r.cache[host]
	r.mu.RUnlock()

	if found && time.Now().Before(entry.expiresAt) && len(entry.ips) > 0 {
		return entry.ips[0], nil
	}

	// Query upstream DoH (Type A: 1, AAAA: 28)
	ips, ttl, err := r.queryDoH(ctx, host, "A")
	if err != nil || len(ips) == 0 {
		// Fallback to standard DNS
		stdIPs, stdErr := net.LookupHost(host)
		if stdErr == nil && len(stdIPs) > 0 {
			return stdIPs[0], nil
		}
		return "", fmt.Errorf("doh resolution failed for %s: %v (std dns: %v)", host, err, stdErr)
	}

	if ttl <= 0 {
		ttl = 300
	}

	// Update cache
	r.mu.Lock()
	r.cache[host] = cacheEntry{
		ips:       ips,
		expiresAt: time.Now().Add(time.Duration(ttl) * time.Second),
	}
	r.mu.Unlock()

	return ips[0], nil
}

func (r *Resolver) queryDoH(ctx context.Context, host string, recordType string) ([]string, int, error) {
	u, err := url.Parse(r.upstreamURL)
	if err != nil {
		return nil, 0, err
	}

	q := u.Query()
	q.Set("name", host)
	q.Set("type", recordType)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Accept", "application/dns-json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("doh server returned HTTP %d", resp.StatusCode)
	}

	var dnsResp DNSResponse
	if err := json.NewDecoder(resp.Body).Decode(&dnsResp); err != nil {
		return nil, 0, err
	}

	var ips []string
	minTTL := 3600

	for _, ans := range dnsResp.Answer {
		if ans.Type == 1 || ans.Type == 28 { // A or AAAA
			ipStr := strings.TrimSpace(ans.Data)
			if net.ParseIP(ipStr) != nil {
				ips = append(ips, ipStr)
				if ans.TTL < minTTL {
					minTTL = ans.TTL
				}
			}
		}
	}

	if len(ips) == 0 {
		return nil, 0, fmt.Errorf("no IP records in DoH response for %s", host)
	}

	return ips, minTTL, nil
}
