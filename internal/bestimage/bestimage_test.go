package bestimage

import "testing"

func TestSelect(t *testing.T) {
	tests := []struct {
		name    string
		primary string
		schema  []Candidate
		meta    []Candidate
		enabled bool
		baseURL string
		want    string
	}{
		{
			name:    "disabled returns primary",
			primary: "https://images.example.com/recipe-320x240.jpg",
			schema: []Candidate{
				{URL: "https://images.example.com/recipe-1280x720.jpg", Width: 1280, Height: 720},
			},
			enabled: false,
			baseURL: "https://recipe.test/template",
			want:    "https://images.example.com/recipe-320x240.jpg",
		},
		{
			name:    "schema larger wins",
			primary: "https://images.example.com/recipe-320x240.jpg",
			schema: []Candidate{
				{URL: "https://images.example.com/recipe-320x240.jpg"},
				{URL: "https://images.example.com/recipe-1280x720.jpg", Width: 1280, Height: 720},
				{URL: "https://images.example.com/recipe-640x480.jpg", Width: 640, Height: 480},
			},
			enabled: true,
			baseURL: "http://recipe.test/template",
			want:    "https://images.example.com/recipe-1280x720.jpg",
		},
		{
			name:    "source priority primary wins tie",
			primary: "http://recipe.test/images/primary-800x600.jpg",
			schema: []Candidate{
				{URL: "https://recipe.test/images/schema-800x600.jpg", Width: 800, Height: 600},
			},
			enabled: true,
			baseURL: "http://recipe.test/template",
			want:    "http://recipe.test/images/primary-800x600.jpg",
		},
		{
			name:    "source priority schema beats opengraph",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/schema.jpg", Width: 500, Height: 500},
			},
			meta: []Candidate{
				{URL: "https://img.test/meta.jpg", Width: 500, Height: 500},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/schema.jpg",
		},
		{
			name:    "https wins within same source",
			primary: "",
			meta: []Candidate{
				{URL: "http://img.test/a.jpg", Width: 600, Height: 400},
				{URL: "https://img.test/b.jpg", Width: 600, Height: 400},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/b.jpg",
		},
		{
			name:    "first seen wins full tie",
			primary: "",
			meta: []Candidate{
				{URL: "https://a.test/p.jpg", Width: 400, Height: 300},
				{URL: "https://b.test/p.jpg", Width: 400, Height: 300},
			},
			enabled: true,
			baseURL: "https://a.test/recipe",
			want:    "https://a.test/p.jpg",
		},
		{
			name:    "explicit order breaks full tie",
			primary: "",
			meta: []Candidate{
				{URL: "https://a.test/p.jpg", Width: 400, Height: 300, Source: "twitter", Order: 10},
				{URL: "https://b.test/p.jpg", Width: 400, Height: 300, Source: "twitter", Order: 2},
			},
			enabled: true,
			baseURL: "https://a.test/recipe",
			want:    "https://b.test/p.jpg",
		},
		{
			name:    "dimensions from url",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/p-1600x900.jpg"},
				{URL: "https://img.test/q.jpg", Width: 1000, Height: 800},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/p-1600x900.jpg",
		},
		{
			name:    "dimensions from query",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/p.jpg?w=1200&h=800"},
				{URL: "https://img.test/q.jpg", Width: 1000, Height: 900},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/p.jpg?w=1200&h=800",
		},
		{
			name:    "url pattern wins over query dimensions",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/p-100x100.jpg?w=1600&h=900"},
				{URL: "https://img.test/q-800x800.jpg"},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/q-800x800.jpg",
		},
		{
			name:    "partial metadata fills missing side from url",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/p-1200x800.jpg", Width: 2000},
				{URL: "https://img.test/q.jpg", Width: 1400, Height: 1000},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/p-1200x800.jpg",
		},
		{
			name:    "query needs both dimensions",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/p.jpg?w=2000", Width: 1000, Height: 800},
				{URL: "https://img.test/q.jpg", Width: 1200, Height: 900},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/q.jpg",
		},
		{
			name:    "single dimension uses square area",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/a.jpg", Width: 1000},
				{URL: "https://img.test/b.jpg", Width: 500, Height: 500},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/a.jpg",
		},
		{
			name:    "relative primary resolves",
			primary: "../images/primary-800x600.jpg",
			enabled: true,
			baseURL: "https://example.com/recipes/one/two",
			want:    "https://example.com/recipes/images/primary-800x600.jpg",
		},
		{
			name:    "junk loses to valid candidate",
			primary: "",
			schema: []Candidate{
				{URL: "https://img.test/logo-2000x2000.png", Width: 2000, Height: 2000},
				{URL: "https://img.test/recipe.jpg", Width: 100, Height: 100},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/recipe.jpg",
		},
		{
			name:    "all junk returns no image",
			primary: "https://img.test/favicon.ico",
			schema: []Candidate{
				{URL: "https://img.test/logo.png", Width: 1, Height: 1},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "",
		},
		{
			name:    "data primary is discarded",
			primary: "data:image/png;base64,AAAA",
			schema: []Candidate{
				{URL: "https://img.test/pic.jpg", Width: 100, Height: 100},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/pic.jpg",
		},
		{
			name:    "only invalid candidates returns original primary",
			primary: "data:image/png;base64,AAAA",
			schema: []Candidate{
				{URL: "images/local.jpg", Width: 5000, Height: 5000},
			},
			enabled: true,
			baseURL: "",
			want:    "data:image/png;base64,AAAA",
		},
		{
			name:    "relative url resolves against base",
			primary: "",
			schema: []Candidate{
				{URL: "../images/pic-800x600.jpg"},
			},
			enabled: true,
			baseURL: "https://example.com/recipes/one/two",
			want:    "https://example.com/recipes/images/pic-800x600.jpg",
		},
		{
			name:    "protocol relative url becomes https",
			primary: "",
			meta: []Candidate{
				{URL: "//cdn.example.com/pic-800x600.jpg"},
			},
			enabled: true,
			baseURL: "http://example.com/recipe",
			want:    "https://cdn.example.com/pic-800x600.jpg",
		},
		{
			name:    "relative url without base is discarded",
			primary: "https://img.test/primary.jpg",
			schema: []Candidate{
				{URL: "images/local.jpg", Width: 5000, Height: 5000},
			},
			enabled: true,
			baseURL: "",
			want:    "https://img.test/primary.jpg",
		},
		{
			name:    "invalid scheme is discarded",
			primary: "",
			meta: []Candidate{
				{URL: "ftp://img.test/pic.jpg", Width: 5000, Height: 5000},
				{URL: "https://img.test/pic.jpg", Width: 100, Height: 100},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/pic.jpg",
		},
		{
			name:    "no candidates returns primary",
			primary: "https://img.test/only.jpg",
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/only.jpg",
		},
		{
			name:    "empty candidate urls are ignored",
			primary: "",
			schema: []Candidate{
				{URL: "   ", Width: 5000, Height: 5000},
				{URL: "https://img.test/pic.jpg", Width: 100, Height: 100},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/pic.jpg",
		},
		{
			name:    "duplicate url merges dimensions",
			primary: "https://img.test/pic-100x100.jpg",
			schema: []Candidate{
				{URL: "https://img.test/pic-100x100.jpg", Width: 1200, Height: 900},
			},
			meta: []Candidate{
				{URL: "https://img.test/other-1000x1000.jpg"},
			},
			enabled: true,
			baseURL: "https://img.test/recipe",
			want:    "https://img.test/pic-100x100.jpg",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Select(test.primary, test.schema, test.meta, test.enabled, test.baseURL)
			if got != test.want {
				t.Fatalf("Select() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		baseURL string
		want    string
	}{
		{"trims whitespace", "  https://example.com/a.jpg  ", "", "https://example.com/a.jpg"},
		{"protocol relative", "//cdn.example.com/a.jpg", "", "https://cdn.example.com/a.jpg"},
		{"relative to directory", "images/a.jpg", "https://example.com/recipes/post", "https://example.com/recipes/images/a.jpg"},
		{"dot segments", "../images/a.jpg", "https://example.com/recipes/one/two", "https://example.com/recipes/images/a.jpg"},
		{"base without scheme", "images/a.jpg", "example.com/recipes/post", "http://example.com/recipes/images/a.jpg"},
		{"protocol relative base", "images/a.jpg", "//example.com/recipes/post", "https://example.com/recipes/images/a.jpg"},
		{"base treated as file", "a.jpg", "https://example.com/recipes", "https://example.com/a.jpg"},
		{"query only", "?w=100", "https://example.com/recipes/post", "https://example.com/recipes/post?w=100"},
		{"relative without base", "images/a.jpg", "", ""},
		{"data url", "data:image/png;base64,AAAA", "https://example.com/recipe", ""},
		{"empty", "   ", "https://example.com/recipe", ""},
		{"other scheme", "ftp://example.com/a.jpg", "https://example.com/recipe", ""},
		{"missing host", "http://", "https://example.com/recipe", ""},
		{"uppercase scheme preserved", "HTTPS://example.com/a.jpg", "", "HTTPS://example.com/a.jpg"},
		{"escaped path preserved", "https://example.com/%69con.png", "", "https://example.com/%69con.png"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := normalizeURL(test.raw, test.baseURL)
			if got != test.want {
				t.Fatalf("normalizeURL(%q, %q) = %q, want %q", test.raw, test.baseURL, got, test.want)
			}
		})
	}
}

func TestDimensionsFromURL(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantWidth  int
		wantHeight int
		wantOK     bool
	}{
		{"path dimensions", "https://img.test/recipe-1280x720.jpg", 1280, 720, true},
		{"uppercase separator", "https://img.test/recipe_1280X720.jpg", 1280, 720, true},
		{"four digit width", "https://img.test/recipe-2024x1000.jpg", 2024, 1000, true},
		{"query short keys", "https://img.test/p.jpg?w=1200&h=800", 1200, 800, true},
		{"query long keys", "https://img.test/p.jpg?width=1200&height=800", 1200, 800, true},
		{"query case insensitive", "https://img.test/p.jpg?W=1200&H=800", 1200, 800, true},
		{"query only width", "https://img.test/p.jpg?w=1200", 0, 0, false},
		{"query only height", "https://img.test/p.jpg?h=800", 0, 0, false},
		{"path pattern beats query", "https://img.test/p-100x100.jpg?w=1600&h=900", 100, 100, true},
		{"too short", "https://img.test/p-99x99.jpg", 0, 0, false},
		{"too long", "https://img.test/p-123456x654321.jpg", 0, 0, false},
		{"no dimensions", "https://img.test/p.jpg", 0, 0, false},
		{"first query value wins", "https://img.test/p.jpg?w=1200&h=800&w=1600&h=1000", 1200, 800, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			width, height, ok := dimensionsFromURL(test.url)
			if width != test.wantWidth || height != test.wantHeight || ok != test.wantOK {
				t.Fatalf("dimensionsFromURL(%q) = (%d, %d, %t), want (%d, %d, %t)",
					test.url, width, height, ok, test.wantWidth, test.wantHeight, test.wantOK)
			}
		})
	}
}

func TestIsJunkURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"favicon", "https://img.test/favicon.ico", true},
		{"apple touch icon", "https://img.test/apple-touch-icon-180x180.png", true},
		{"icon suffix", "https://img.test/icon-32.png", true},
		{"icon dotted suffix", "https://img.test/icon.32.png", true},
		{"logo", "https://img.test/logo.svg", true},
		{"prefixed logo", "https://img.test/my-logo.png", true},
		{"nested icon", "https://img.test/assets/icons/icon.png", true},
		{"iconic is not junk", "https://img.test/images/iconic.jpg", false},
		{"logotype is not junk", "https://img.test/logotype.png", false},
		{"logo suffix", "https://img.test/cropped-New-Dad_s-Kitchen-LOGO_F3.jpg", true},
		{"favicon suffix", "https://img.test/Favicon2020-copy-1024x1024.jpg", true},
		{"recipe placeholder", "https://img.test/default_images/recipe_placeholder_1.jpg", true},
		{"default image", "https://img.test/foodnetwork-image-default.webp", true},
		{"query is not checked", "https://img.test/recipe.jpg?ref=logo", false},
		{"ordinary image", "https://img.test/recipe.jpg", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isJunkURL(test.url); got != test.want {
				t.Fatalf("isJunkURL(%q) = %t, want %t", test.url, got, test.want)
			}
		})
	}
}
