package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestLoveFoodFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta name="og:article:author" content="Jane Doe">
	<meta name="og:title" content="Test Recipe">
	<meta name="og:description" content="Tasty. ">
	<meta name="og:image" content="https://example.com/image.jpg">
</head><body>
<div class="layout__item">
	<strong>For the sauce</strong>
	<ul name="ingredients-metric"><li>1  Shallot</li><li>2 tbsp <span>olive oil</span></li></ul>
	<ul name="ingredients-imperial"><li>ignored</li></ul>
</div>
<div class="layout__item"><ul>
	<li><strong>Cuisine:</strong> British</li>
	<li><strong>Recipe Type:</strong> Baking </li>
	<li><strong>Preparation Time:</strong> 30 mins</li>
	<li><strong>Cooking Time:</strong> 13 mins</li>
	<li><strong>Serves:</strong> 20</li>
</ul></div>
<div class="content__step-by-step"><ol><li> Mix  the batter. </li><li>Bake.</li></ol></div>
</body></html>`)

	for name, want := range map[string]any{
		"author":       "Jane Doe",
		"title":        "Test Recipe",
		"description":  "Tasty. ",
		"image":        "https://example.com/image.jpg",
		"category":     "Baking",
		"cuisine":      "British",
		"yields":       "20 servings",
		"prep_time":    30,
		"cook_time":    13,
		"total_time":   43,
		"instructions": "Mix  the batter.\nBake.",
	} {
		value, handled, err := loveFoodScraper.Fields[name](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", name, handled, err)
		}
		if !reflect.DeepEqual(value, want) {
			t.Fatalf("%s = %#v, want %#v", name, value, want)
		}
	}

	value, _, err := loveFoodScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantIngredients := []string{"1  Shallot", "2 tbspolive oil"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	// applySite refreshes the effective ingredient list before grouping.
	ctx.Ingredients = value.([]string)
	value, _, err = loveFoodScraper.Fields["ingredient_groups"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	groups := value.([]grouping.Group)
	if len(groups) != 1 || groups[0].Purpose != "For the sauce" {
		t.Fatalf("ingredient_groups = %#v", groups)
	}
	if !reflect.DeepEqual(groups[0].Ingredients, wantIngredients) {
		t.Fatalf("group ingredients = %#v", groups[0].Ingredients)
	}
}

func TestLoveFoodMissingTimesAndMeta(t *testing.T) {
	ctx := testContext(t, `<html><body><ul><li><strong>Serves:</strong> 4</li></ul></body></html>`)

	for _, name := range []string{"author", "title", "description", "image", "category", "cuisine"} {
		value, handled, err := loveFoodScraper.Fields[name](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", name, handled, err)
		}
		if value != nil {
			t.Fatalf("%s = %#v, want nil", name, value)
		}
	}

	value, handled, err := loveFoodScraper.Fields["total_time"](ctx)
	if err != nil || !handled {
		t.Fatalf("total_time: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("total_time = %#v, want nil", value)
	}

	value, _, err = loveFoodScraper.Fields["yields"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "4 servings" {
		t.Fatalf("yields = %#v", value)
	}
}
