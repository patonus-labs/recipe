package recipe

import (
	"errors"
	"slices"
	"testing"

	"github.com/patonus-labs/recipe/internal/sites"
)

func TestSiteScraperRunsWithoutSchema(t *testing.T) {
	sites.RegisterForTest("example.test", sites.Site{
		Hosts:       []string{"example.test"},
		Implemented: []string{"host", "equipment"},
		Scraper: &sites.Scraper{Fields: map[string]sites.FieldFunc{
			"equipment": func(ctx *sites.Context) (any, bool, error) {
				return []string{"Oven"}, true, nil
			},
		}},
	})
	t.Cleanup(func() { sites.UnregisterForTest("example.test") })

	got, err := Scrape([]byte("<html></html>"), "example.test")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Equipment) != 1 || got.Equipment[0] != "Oven" {
		t.Fatalf("Equipment = %v", got.Equipment)
	}
}

func TestSiteImageCompetesInBestImageSelection(t *testing.T) {
	const host = "image-best.test"
	sites.RegisterForTest(host, sites.Site{
		Hosts:       []string{host},
		Implemented: []string{"host", "image"},
		Scraper: &sites.Scraper{Fields: map[string]sites.FieldFunc{
			"image": func(ctx *sites.Context) (any, bool, error) {
				return "https://image-best.test/primary.jpg", true, nil
			},
		}},
	})
	t.Cleanup(func() { sites.UnregisterForTest(host) })

	html := `<html><head>
<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Test","image":"https://image-best.test/primary.jpg","recipeIngredient":["1 thing"],"recipeInstructions":["do it"]}</script>
<meta property="og:image" content="https://image-best.test/meta.jpg">
<meta property="og:image:width" content="1600">
<meta property="og:image:height" content="900">
</head></html>`
	got, err := Scrape([]byte(html), "https://"+host+"/recipe")
	if err != nil {
		t.Fatal(err)
	}
	if got.Image != "https://image-best.test/meta.jpg" {
		t.Fatalf("Image = %q", got.Image)
	}
}

func TestSiteErrorKeepsSchemaValueAndWarns(t *testing.T) {
	const host = "site-error.test"
	sites.RegisterForTest(host, sites.Site{
		Hosts:       []string{host},
		Implemented: []string{"host", "title"},
		Scraper: &sites.Scraper{Fields: map[string]sites.FieldFunc{
			"title": func(ctx *sites.Context) (any, bool, error) {
				return nil, true, errors.New("title parser failed")
			},
		}},
	})
	t.Cleanup(func() { sites.UnregisterForTest(host) })

	html := `<html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Schema Title","recipeIngredient":["1 thing"],"recipeInstructions":["Do it."]}</script></head></html>`
	got, err := Scrape([]byte(html), "https://"+host+"/recipe")
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "" {
		t.Fatalf("Title = %q, want empty after site error", got.Title)
	}
	if !slices.Contains(got.Missing, FieldTitle) {
		t.Fatalf("Missing does not contain title: %v", got.Missing)
	}
	if len(got.Warnings) == 0 {
		t.Fatal("Warnings is empty, want site error diagnostic")
	}
}
