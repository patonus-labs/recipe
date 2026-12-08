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

func TestSiteImageCompetesInBestImageSelection(t *testing.T) {
	const host = "image-best.test"
	sites.Registry[host] = sites.Site{
		Hosts:       []string{host},
		Implemented: []string{"host", "image"},
		Scraper: &sites.Scraper{Fields: map[string]sites.FieldFunc{
			"image": func(ctx *sites.Context) (any, bool, error) {
				return "https://image-best.test/primary.jpg", true, nil
			},
		}},
	}
	t.Cleanup(func() { delete(sites.Registry, host) })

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
