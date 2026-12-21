package recipe

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mojeWypiekiMetaEntry struct {
	URL  string `json:"url"`
	HTML string `json:"html"`
}

func TestMojeWypiekiCorpus(t *testing.T) {
	t.Parallel()

	fixtureDir := filepath.Join("testdata", "sites", "mojewypieki.com")
	metaBytes, err := os.ReadFile(filepath.Join(fixtureDir, "metadata.json"))
	if err != nil {
		t.Fatal(err)
	}
	var entries []mojeWypiekiMetaEntry
	if err := json.Unmarshal(metaBytes, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) < 10 {
		t.Fatalf("corpus has %d fixtures, want at least 10", len(entries))
	}

	for _, entry := range entries {
		entry := entry
		t.Run(strings.TrimSuffix(entry.HTML, ".html"), func(t *testing.T) {
			t.Parallel()
			htmlBytes, err := os.ReadFile(filepath.Join(fixtureDir, entry.HTML))
			if err != nil {
				t.Fatal(err)
			}
			got, err := Scrape(htmlBytes, entry.URL, WithRequireComplete())
			if err != nil {
				t.Fatalf("Scrape: %v", err)
			}
			if len(got.Ingredients) < 2 {
				t.Fatalf("ingredients = %#v, want at least 2", got.Ingredients)
			}
			if len(got.InstructionsStructured) == 0 {
				t.Fatalf("instructions are empty")
			}
			for _, ingredient := range got.Ingredients {
				if strings.HasPrefix(strings.ToLower(ingredient), "składniki") {
					t.Errorf("ingredient looks like a heading: %q", ingredient)
				}
			}
			for _, step := range got.InstructionsStructured {
				lower := strings.ToLower(step.Text)
				if strings.Contains(lower, "smacznego") || strings.HasPrefix(lower, "źródło") {
					t.Errorf("instruction contains boilerplate: %q", step.Text)
				}
				if strings.HasSuffix(step.Text, ":") || lower == "wykonanie" {
					t.Errorf("instruction looks like a heading: %q", step.Text)
				}
			}
		})
	}
}
