package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func tofooTestField(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := tofooScraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("field %q was not handled", field)
	}
	return value
}

func TestTofooFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="hero__content">
<ul class="hero__cats"><li>Naked</li><li>Lunch</li></ul>
<h1>Banh Mi</h1>
<ul class="hero__stats">
<li><strong>Serves:</strong> 2 people</li>
<li><strong>Prep:</strong> 5 mins</li>
<li><strong>Cooking:</strong> 15 mins</li>
</ul>
</div>
<div class="recipe_details__ingredients"><div class="recipe_details__ingredient">
<h5>For the Tofoo</h5>
<ul><li>1 pack tofu</li><li>2 tbsp oil</li></ul>
<h5>For the sauce</h5>
<ul><li>1 tbsp soy</li></ul>
</div></div>
<div class="recipe_details__steps"><div class="recipe_details__steps__ol">
<ol><li>Mix.</li><li>Bake.</li></ol>
</div></div>
</body></html>`)
	checks := map[string]any{
		"author":       "The Tofoo co.",
		"title":        "Banh Mi",
		"keywords":     []string{"Naked", "Lunch"},
		"yields":       "2 servings",
		"prep_time":    5,
		"cook_time":    15,
		"total_time":   20,
		"ingredients":  []string{"1 pack tofu", "2 tbsp oil", "1 tbsp soy"},
		"instructions": "Mix.\nBake.",
	}
	for field, want := range checks {
		if got := tofooTestField(t, field, ctx); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}

	ctx.Ingredients = []string{"1 pack tofu", "2 tbsp oil", "1 tbsp soy"}
	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 pack tofu", "2 tbsp oil"}, Purpose: "For the Tofoo"},
		{Ingredients: []string{"1 tbsp soy"}, Purpose: "For the sauce"},
	}
	if got := tofooTestField(t, "ingredient_groups", ctx); !reflect.DeepEqual(got, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", got, wantGroups)
	}
}

func TestTofooMissingHeroStats(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="hero__content"><h1>Recipe</h1></div></body></html>`)
	for _, field := range []string{"prep_time", "cook_time", "total_time"} {
		if got := tofooTestField(t, field, ctx); got != 0 {
			t.Fatalf("%s = %#v, want 0", field, got)
		}
	}
	if got := tofooTestField(t, "yields", ctx); got != nil {
		t.Fatalf("yields = %#v, want nil", got)
	}
	if got := tofooTestField(t, "keywords", ctx); !reflect.DeepEqual(got, []string{}) {
		t.Fatalf("keywords = %#v, want empty slice", got)
	}
}
