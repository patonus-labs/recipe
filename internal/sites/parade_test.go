package sites

import (
	"os"
	"testing"
)

func TestParadeFieldsOnFixtures(t *testing.T) {
	fixtures := []struct {
		file        string
		description string
		category    string
	}{
		{
			file:        "garlic-bread.html",
			description: "Parade Chef Jon Ashton shows you how to make homemade garlic bread with his easy, cheesy recipe.",
			category:    "Recipes",
		},
		{
			file:        "easy-beef-enchiladas.html",
			description: "This best beef enchilada recipe has a short ingredient list and can be on the table in under one hour.",
			category:    "Recipes",
		},
	}
	for _, fixture := range fixtures {
		html, err := os.ReadFile("../../testdata/sites/parade.com/" + fixture.file)
		if err != nil {
			t.Fatal(err)
		}
		ctx := testContext(t, string(html))

		value, handled, err := paradeScraper.Fields["description"](ctx)
		if err != nil || !handled {
			t.Fatalf("%s description: handled=%v err=%v", fixture.file, handled, err)
		}
		if value != fixture.description {
			t.Errorf("%s description = %q, want %q", fixture.file, value, fixture.description)
		}

		value, handled, err = paradeScraper.Fields["category"](ctx)
		if err != nil || !handled {
			t.Fatalf("%s category: handled=%v err=%v", fixture.file, handled, err)
		}
		if value != fixture.category {
			t.Errorf("%s category = %q, want %q", fixture.file, value, fixture.category)
		}
	}
}

func TestParadeFieldsPreferSchemaAndFallbacks(t *testing.T) {
	ctx := testContext(t, `<html><head>
		<meta name="description" content="Meta description" />
		<meta property="og:description" content="OG description" />
		<meta property="article:section" content="Recipes" />
		<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Test","description":"Schema description","recipeCategory":"Dinner","recipeIngredient":["1 egg"],"recipeInstructions":[]}</script>
	</head><body></body></html>`)

	value, handled, err := paradeScraper.Fields["description"](ctx)
	if err != nil || !handled {
		t.Fatalf("description: handled=%v err=%v", handled, err)
	}
	if value != "Schema description" {
		t.Errorf("description = %q, want schema description", value)
	}

	value, handled, err = paradeScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "Dinner" {
		t.Errorf("category = %q, want Dinner", value)
	}

	ctx = testContext(t, `<html><head>
		<meta property="og:description" content="OG description" />
		<meta property="article:section" content="Recipes" />
	</head><body></body></html>`)
	value, _, err = paradeScraper.Fields["description"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "OG description" {
		t.Errorf("description = %q, want OG description", value)
	}
	value, _, err = paradeScraper.Fields["category"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Recipes" {
		t.Errorf("category = %q, want Recipes", value)
	}
}
