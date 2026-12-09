package host

import (
	"errors"
	"strings"
	"testing"
)

// FuzzHost exercises the upstream-compatible host regex with arbitrary source
// URLs. Successful parses must return a hostname; failures must be classified
// as ErrInvalidURL.
func FuzzHost(f *testing.F) {
	for _, seed := range []string{
		"",
		"https://example.com/recipe",
		"http://example.com",
		"https://www.example.com/recipe",
		"http://www.example.com:8080/path?x=1",
		"https://example.com:80",
		"https://WWW.example.com/path",
		"HTTPS://WWW.EXAMPLE.COM:443/X",
		"example.com/recipe",
		"example.com?x=1",
		"user:pass@example.com:8080/path",
		"https://user:pass@example.com/path",
		"https://example.com\n",
		"https://example.com\n/path",
		"://bad",
		"http://",
		"https://:",
		"https:///path",
		"https://例え.テスト/レシピ",
		string([]byte{0xff, 0xfe, ':', '/', '/', 'b', 'a', 'd'}),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, rawURL string) {
		if len(rawURL) > 4096 {
			return
		}

		host, err := Host(rawURL)
		if err != nil {
			if !errors.Is(err, ErrInvalidURL) {
				t.Fatalf("Host(%q) error = %v, want ErrInvalidURL", rawURL, err)
			}
			if host != "" {
				t.Fatalf("Host(%q) returned host %q with an error", rawURL, host)
			}
			return
		}
		if host == "" {
			t.Fatalf("Host(%q) returned an empty host and nil error", rawURL)
		}
		if strings.Contains(host, "://") {
			t.Fatalf("Host(%q) returned %q, which still contains a scheme", rawURL, host)
		}
	})
}
