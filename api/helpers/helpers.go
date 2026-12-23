// Package helpers validates user input and generates short codes.
package helpers

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/url"
	"regexp"
	"strings"

	"github.com/asaskevich/govalidator"
)

const (
	codeAlphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	codeLength   = 7
)

var (
	ErrInvalidURL = errors.New("enter a valid http or https URL")
	ErrOwnDomain  = errors.New("links to this shortener can't be shortened")

	shortPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)

	// Paths the app itself serves.
	reserved = map[string]bool{"api": true, "assets": true, "health": true}
)

// EnforceHTTP adds http:// to a URL that was typed without a scheme.
func EnforceHTTP(rawURL string) string {
	if !strings.Contains(rawURL, "://") {
		return "http://" + rawURL
	}
	return rawURL
}

// NormalizeURL cleans up and validates a destination URL. ownHost is the
// shortener's hostname, which is refused because it would allow redirect loops.
func NormalizeURL(rawURL, ownHost string) (string, error) {
	rawURL = EnforceHTTP(strings.TrimSpace(rawURL))

	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || !govalidator.IsURL(parsed.String()) {
		return "", ErrInvalidURL
	}
	// "https://google.com@evil.com" goes to evil.com, so credentials are only
	// useful for disguising a link.
	if parsed.User != nil {
		return "", ErrInvalidURL
	}
	// Without a dot (or a colon, for IPv6) it's a stray word, not a public host.
	if !strings.ContainsAny(parsed.Hostname(), ".:") {
		return "", ErrInvalidURL
	}
	if bareHost(parsed.Hostname()) == bareHost(ownHost) {
		return "", ErrOwnDomain
	}
	return parsed.String(), nil
}

func bareHost(host string) string {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	return strings.TrimPrefix(host, "www.")
}

// IsShortCode reports whether s has the shape of a short code.
func IsShortCode(s string) bool { return shortPattern.MatchString(s) }

// IsReserved reports whether s is a path the app needs for itself.
func IsReserved(s string) bool { return reserved[strings.ToLower(s)] }

// NewShortCode returns a random short code.
func NewShortCode() (string, error) {
	code := make([]byte, codeLength)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", err
		}
		code[i] = codeAlphabet[n.Int64()]
	}
	return string(code), nil
}
