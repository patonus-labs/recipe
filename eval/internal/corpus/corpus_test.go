package corpus

import (
	"path/filepath"
	"testing"
)

func TestDiscoverPinnedCorpus(t *testing.T) {
	root, err := filepath.Abs("../../datasets/recipe-scrapers-15.14.0")
	if err != nil {
		t.Fatal(err)
	}
	cases, err := Discover(root)
	if err != nil {
		t.Skipf("pinned corpus not present: %v", err)
	}
	if len(cases) < 1000 {
		t.Fatalf("expected at least 1000 fixtures, got %d", len(cases))
	}
	for _, c := range cases {
		if c.Host == "" || c.URL != c.Host || c.HTMLSHA256 == "" {
			t.Fatalf("incomplete case: %+v", c)
		}
	}
}
