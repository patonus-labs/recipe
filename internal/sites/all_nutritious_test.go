package sites

import (
	"reflect"
	"testing"
)

func allNutritiousTestField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	fn := allNutritiousScraper.Fields[field]
	if fn == nil {
		t.Fatalf("allnutritious field %q is not implemented", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("allnutritious field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("allnutritious field %q was not handled", field)
	}
	return value
}

func TestAllNutritiousForwardsSchemaFields(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe",
	 "name":"Soup","author":{"@type":"Person","name":"Ada"},
	 "recipeCategory":"Dinner","recipeCuisine":"American",
	 "description":"Tasty soup.","image":"https://example.com/soup.jpg",
	 "recipeIngredient":["1 cup water"],
	 "recipeInstructions":[{"@type":"HowToStep","text":"Boil."}],
	 "totalTime":"PT30M","recipeYield":"4 bowls"}
	</script></head><body></body></html>`)

	checks := map[string]any{
		"author":       "Ada",
		"title":        "Soup",
		"category":     "Dinner",
		"cuisine":      "American",
		"description":  "Tasty soup.",
		"image":        "https://example.com/soup.jpg",
		"ingredients":  []string{"1 cup water"},
		"instructions": "Boil.",
		"total_time":   30,
		"yields":       "4 bowls",
	}
	for field, want := range checks {
		if got := allNutritiousTestField(t, ctx, field); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}
	if got := allNutritiousTestField(t, ctx, "ratings"); got != nil {
		t.Fatalf("ratings = %#v, want nil", got)
	}
}
