package conformance

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPinnedCorpus(t *testing.T) {
	root := Root()
	if _, err := os.Stat(filepath.Join(root, "tests", "test_data")); err != nil {
		t.Skipf("pinned corpus not available: %v", err)
	}
	cases, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) < 1000 {
		t.Fatalf("loaded %d cases, want at least 1000", len(cases))
	}
	for _, c := range cases {
		if c.ID == "" || c.Host == "" || len(c.Expected) == 0 {
			t.Fatalf("incomplete case: %+v", c)
		}
	}
}
