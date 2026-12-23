package helpers

import (
	"errors"
	"testing"
)

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name, input, want string
		err               error
	}{
		{name: "https", input: "https://example.com/a?b=c#d", want: "https://example.com/a?b=c#d"},
		{name: "adds scheme", input: "example.com/path", want: "http://example.com/path"},
		{name: "trims spaces", input: "  https://example.com ", want: "https://example.com"},
		{name: "host starting with http", input: "httpbin.org/get", want: "http://httpbin.org/get"},
		{name: "own name in the path", input: "https://example.com/sho.rt", want: "https://example.com/sho.rt"},
		{name: "IP address", input: "http://203.0.113.7:8080/x", want: "http://203.0.113.7:8080/x"},
		{name: "single word", input: "nope", err: ErrInvalidURL},
		{name: "empty", input: "", err: ErrInvalidURL},
		{name: "shorter than a scheme", input: "abc", err: ErrInvalidURL},
		{name: "not a URL", input: "hello world", err: ErrInvalidURL},
		{name: "javascript", input: "javascript:alert(1)", err: ErrInvalidURL},
		{name: "javascript with slashes", input: "javascript://example.com/%0aalert(1)", err: ErrInvalidURL},
		{name: "ftp", input: "ftp://example.com", err: ErrInvalidURL},
		{name: "disguised host", input: "https://google.com@evil.com", err: ErrInvalidURL},
		{name: "header injection", input: "https://example.com/\r\nSet-Cookie: a=b", err: ErrInvalidURL},
		{name: "own domain", input: "https://sho.rt/abc", err: ErrOwnDomain},
		{name: "own domain, variations", input: "HTTP://WWW.Sho.rt:80/abc", err: ErrOwnDomain},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeURL(tt.input, "sho.rt")
			if !errors.Is(err, tt.err) || got != tt.want {
				t.Errorf("NormalizeURL(%q) = %q, %v; want %q, %v", tt.input, got, err, tt.want, tt.err)
			}
		})
	}
}

func TestNewShortCode(t *testing.T) {
	seen := map[string]bool{}
	for range 1000 {
		code, err := NewShortCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != codeLength || !IsShortCode(code) {
			t.Fatalf("bad code %q", code)
		}
		if seen[code] {
			t.Fatalf("code %q repeated", code)
		}
		seen[code] = true
	}
}
