package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const maxPageBytes = 5 << 20

var whitespace = regexp.MustCompile(`\s+`)

type Scraper struct {
	timeout time.Duration
}

func NewScraper(timeout time.Duration) *Scraper {
	return &Scraper{timeout: timeout}
}

func (s *Scraper) Fetch(ctx context.Context, rawURL string) (string, string, error) {
	if err := ValidateURL(ctx, rawURL); err != nil {
		return "", "", err
	}

	transport := &http.Transport{
		Proxy:                 nil,
		DisableKeepAlives:     true,
		TLSHandshakeTimeout:   s.timeout,
		ResponseHeaderTimeout: s.timeout,
		DialContext:           safeDialContext,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   s.timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return ValidateURL(req.Context(), req.URL.String())
		},
	}
	defer transport.CloseIdleConnections()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", "", fmt.Errorf("create website request: %w", err)
	}
	req.Header.Set("User-Agent", "SiteChangeTracker/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", "", fmt.Errorf("fetch website: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", fmt.Errorf("website returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes+1))
	if err != nil {
		return "", "", fmt.Errorf("read website response: %w", err)
	}
	if len(body) > maxPageBytes {
		return "", "", fmt.Errorf("website response exceeds %d bytes", maxPageBytes)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return "", "", fmt.Errorf("parse website HTML: %w", err)
	}
	doc.Find("script,style,noscript,svg,iframe,canvas,template,nav,footer,header").Remove()
	var blocks []string
	doc.Find("h1,h2,h3,h4,h5,h6,p,li,td,th,blockquote,pre").Each(func(_ int, selection *goquery.Selection) {
		text := normalizeText(selection.Text())
		if text != "" && (len(blocks) == 0 || blocks[len(blocks)-1] != text) {
			blocks = append(blocks, text)
		}
	})
	if len(blocks) == 0 {
		blocks = append(blocks, normalizeText(doc.Find("body").Text()))
	}
	content := strings.Join(blocks, "\n")
	if content == "" {
		return "", "", errors.New("website contains no readable text")
	}
	sum := sha256.Sum256([]byte(content))
	return content, hex.EncodeToString(sum[:]), nil
}

func normalizeText(value string) string {
	return strings.TrimSpace(whitespace.ReplaceAllString(value, " "))
}

func ValidateURL(ctx context.Context, rawURL string) error {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil || parsed.Hostname() == "" || parsed.User != nil {
		return errors.New("URL must be an absolute HTTP or HTTPS URL without credentials")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("URL scheme must be http or https")
	}
	if port := parsed.Port(); port != "" && port != "80" && port != "443" {
		return errors.New("URL port must be 80 or 443")
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return errors.New("local hostnames are not allowed")
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return fmt.Errorf("resolve website host: %w", err)
	}
	if len(ips) == 0 {
		return errors.New("website host has no IP addresses")
	}
	for _, addr := range ips {
		if !isPublicIP(addr.IP) {
			return errors.New("website host resolves to a non-public IP address")
		}
	}
	return nil
}

func isPublicIP(ip net.IP) bool {
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return false
	}
	if v4 := ip.To4(); v4 != nil {
		if v4.IsPrivate() || v4.IsLoopback() || v4.IsLinkLocalUnicast() {
			return false
		}
		for _, subnet := range []string{
			"0.0.0.0/8", "100.64.0.0/10", "192.0.0.0/24", "192.0.2.0/24",
			"198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24", "224.0.0.0/4", "240.0.0.0/4",
		} {
			_, network, _ := net.ParseCIDR(subnet)
			if network.Contains(v4) {
				return false
			}
		}
		return true
	}
	for _, subnet := range []string{"::/128", "::1/128", "64:ff9b:1::/48", "2001::/23", "2001:db8::/32", "fc00::/7", "fe80::/10", "ff00::/8"} {
		_, network, _ := net.ParseCIDR(subnet)
		if network.Contains(ip) {
			return false
		}
	}
	return true
}

func safeDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if port != "80" && port != "443" {
		return nil, errors.New("connection port is not allowed")
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second}
	for _, addr := range ips {
		if !isPublicIP(addr.IP) {
			continue
		}
		conn, dialErr := dialer.DialContext(ctx, network, net.JoinHostPort(addr.IP.String(), port))
		if dialErr == nil {
			return conn, nil
		}
		err = dialErr
	}
	if err == nil {
		err = errors.New("website host has no public IP address")
	}
	return nil, err
}
