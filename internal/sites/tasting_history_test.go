package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestTastingHistoryFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:description" content="A festive dish">
</head><body>
<h1>  Test Dish  </h1>
<a class="blog-item-tag">dessert</a><a class="blog-item-tag"> snack </a>
<img src="https://example.com/ignored.jpg">
<img data-image="https://example.com/dish.jpg">
<div class="sqs-col-4 span-4"><div class="sqs-block markdown-block sqs-block-markdown"><div class="sqs-block-content">
<ul><li> 1 cup sugar </li><li>2 eggs</li></ul>
<p><strong>Sauce</strong></p>
<ul><li>1 tbsp butter</li></ul>
<p>*Note</p>
</div></div></div>
<div class="sqs-col-8 span-8"><div class="sqs-block-content"><ol><li> Mix  well. </li><li>Bake.</li></ol></div></div>
</body></html>`)

	for name, want := range map[string]any{
		"site_name":    "Tasting History",
		"author":       "Max Miller",
		"title":        "  Test Dish  ",
		"category":     "dessert, snack",
		"description":  "A festive dish",
		"image":        "https://example.com/dish.jpg",
		"total_time":   nil,
		"yields":       nil,
		"instructions": "Mix  well.\nBake.",
	} {
		value, handled, err := tastingHistoryScraper.Fields[name](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", name, handled, err)
		}
		if !reflect.DeepEqual(value, want) {
			t.Fatalf("%s = %#v, want %#v", name, value, want)
		}
	}

	value, _, err := tastingHistoryScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantIngredients := []string{"1 cup sugar", "2 eggs", "1 tbsp butter"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	ctx.Ingredients = value.([]string)
	value, _, err = tastingHistoryScraper.Fields["ingredient_groups"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	groups := value.([]grouping.Group)
	if len(groups) != 2 {
		t.Fatalf("ingredient_groups = %#v", groups)
	}
	if groups[0].Purpose != "" || !reflect.DeepEqual(groups[0].Ingredients, []string{"1 cup sugar", "2 eggs"}) {
		t.Fatalf("first group = %#v", groups[0])
	}
	if groups[1].Purpose != "Sauce" || !reflect.DeepEqual(groups[1].Ingredients, []string{"1 tbsp butter"}) {
		t.Fatalf("second group = %#v", groups[1])
	}
}

func TestTastingHistoryMissingOptionalFields(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="sqs-col-4 span-4"><div class="sqs-block-content"><p>No list</p></div></div></body></html>`)

	for _, name := range []string{"category", "description", "image", "title"} {
		value, handled, err := tastingHistoryScraper.Fields[name](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", name, handled, err)
		}
		if value != nil {
			t.Fatalf("%s = %#v, want nil", name, value)
		}
	}

	value, handled, err := tastingHistoryScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, []string{}) {
		t.Fatalf("ingredients = %#v, want empty list", value)
	}
}
