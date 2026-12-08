package recipe

import (
	"testing"

	"github.com/patonus-labs/recipe/internal/sites"
)

func TestSiteScraperRunsWithoutSchema(t *testing.T) {
	sites.Registry["example.test"] = sites.Site{
		Hosts:       []string{"example.test"},
		Implemented: []string{"host", "equipment"},
		Scraper: &sites.Scraper{Fields: map[string]sites.FieldFunc{
			"equipment": func(ctx *sites.Context) (any, bool, error) {
				return []string{"Oven"}, true, nil
			},
		}},
	}
	t.Cleanup(func() { delete(sites.Registry, "example.test") })

	got, err := Scrape([]byte("<html></html>"), "example.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Equipment) != 1 || got.Equipment[0] != "Oven" {
		t.Fatalf("Equipment = %v", got.Equipment)
	}
}
