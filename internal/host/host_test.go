package host

import (
	"errors"
	"strings"
	"testing"
)

func TestHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "https",
			url:  "https://example.com/recipe",
			want: "example.com",
		},
		{
			name: "http",
			url:  "http://example.com",
			want: "example.com",
		},
		{
			name: "www",
			url:  "https://www.example.com/recipe",
			want: "example.com",
		},
		{
			name: "www with port path and query",
			url:  "http://www.example.com:8080/path?x=1",
			want: "example.com",
		},
		{
			name: "port without path",
			url:  "https://example.com:80",
			want: "example.com",
		},
		{
			name: "zero padded port",
			url:  "https://example.com:080/path",
			want: "example.com",
		},
		{
			name: "uppercase WWW is preserved",
			url:  "https://WWW.example.com/path",
			want: "WWW.example.com",
		},
		{
			name: "uppercase scheme and host are preserved",
			url:  "HTTPS://WWW.EXAMPLE.COM:443/X",
			want: "WWW.EXAMPLE.COM",
		},
		{
			name: "mixed case host is preserved",
			url:  "https://www.EXAMPLE.com/x",
			want: "EXAMPLE.com",
		},
		{
			name: "trailing dot",
			url:  "https://example.com./path",
			want: "example.com.",
		},
		{
			name: "trailing dot after www",
			url:  "https://www.example.com./x",
			want: "example.com.",
		},
		{
			name: "only one www is removed",
			url:  "https://www.www.example.com",
			want: "www.example.com",
		},
		{
			name: "unicode IDN",
			url:  "https://bücher.example/path",
			want: "bücher.example",
		},
		{
			name: "punycode IDN",
			url:  "https://xn--bcher-kva.example/path",
			want: "xn--bcher-kva.example",
		},
		{ //nolint:gosec // fixture for userinfo parsing
			name: "userinfo with password and port",
			url:  "https://user:pass@example.com:8080/path",
			want: "example.com",
		},
		{
			name: "userinfo without password",
			url:  "https://user@example.com/path",
			want: "example.com",
		},
		{
			name: "no scheme",
			url:  "example.com/path",
			want: "example.com",
		},
		{
			name: "no scheme with port",
			url:  "example.com:80/path",
			want: "example.com",
		},
		{
			name: "path and query",
			url:  "https://example.com/path?q=1",
			want: "example.com",
		},
		{
			name: "path with fragment",
			url:  "https://example.com/path#frag",
			want: "example.com",
		},
		{
			name: "double slash path",
			url:  "https://example.com//double",
			want: "example.com",
		},
		{
			name: "query without path is part of the host",
			url:  "https://example.com?x=1",
			want: "example.com?x=1",
		},
		{
			name: "fragment without path is part of the host",
			url:  "https://example.com#frag",
			want: "example.com#frag",
		},
		{
			name: "query alone is treated as the host",
			url:  "?x=1",
			want: "?x=1",
		},
		{
			name: "unicode digits are a valid port",
			url:  "https://example.com:٨٠/path",
			want: "example.com",
		},
		{
			name: "trailing newline after path",
			url:  "https://example.com/path\n",
			want: "example.com",
		},
		{
			name: "trailing newline without path is part of the host",
			url:  "https://example.com\n",
			want: "example.com\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Host(tt.url)
			if err != nil {
				t.Fatalf("Host(%q) error = %v", tt.url, err)
			}
			if got != tt.want {
				t.Errorf("Host(%q) = %q, want %q", tt.url, got, tt.want)
			}
		})
	}
}

func TestHostInvalid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		url  string
	}{
		{name: "empty", url: ""},
		{name: "scheme only", url: "https://"},
		{name: "scheme and slash", url: "https:///path"},
		{name: "path only", url: "/path"},
		{name: "protocol relative", url: "//example.com/x"},
		{name: "non-numeric port", url: "https://example.com:notaport/path"},
		{name: "empty port", url: "https://example.com:/path"},
		{name: "www without host", url: "https://www."},
		{name: "text before URL on previous line", url: "line1\nhttps://example.com/x"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := Host(tt.url)
			if !errors.Is(err, ErrInvalidURL) {
				t.Fatalf("Host(%q) error = %v, want ErrInvalidURL", tt.url, err)
			}
			if got != "" {
				t.Errorf("Host(%q) = %q, want empty host on error", tt.url, got)
			}
		})
	}
}

func TestHostErrorRedactsCredentials(t *testing.T) {
	t.Parallel()
	_, err := Host("https://user:supersecret@example.com:80:80/recipe")
	if !errors.Is(err, ErrInvalidURL) {
		t.Fatalf("error = %v, want ErrInvalidURL", err)
	}
	if strings.Contains(err.Error(), "supersecret") || strings.Contains(err.Error(), "user:") {
		t.Fatalf("error leaks credentials: %v", err)
	}
}
