package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func p7s8Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
	t.Helper()
	fn := scraper.Fields[field]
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

func TestDishnzIngredientGroupsAndIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div itemprop="ingredients"><p><strong>Meatballs&nbsp;</strong><br>
	400 grams lamb mince<br>
	2 cloves garlic<br>
	<strong>Sauce</strong><br>
	2 tablespoons oil<br>
	<em>1 onion</em></p></div>
	</body></html>`)

	groups := p7s8Field(t, dishnzScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"400 grams lamb mince", "2 cloves garlic"}, Purpose: "Meatballs"},
		{Ingredients: []string{"2 tablespoons oil", "1 onion"}, Purpose: "Sauce"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, wantGroups)
	}

	wantIngredients := []string{"400 grams lamb mince", "2 cloves garlic", "2 tablespoons oil", "1 onion"}
	ingredients := p7s8Field(t, dishnzScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
}

func TestDishnzContentFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1> Tikka Masala </h1>
	<span itemprop="author">Recipe by <i>Claire Aldous</i></span>
	<img itemprop="image" src="/assets/curry.jpg">
	<div class="sub-description-block"><h2>Serves: 4</h2></div>
	<div class="article-header__group2"><div><p> A quick curry. </p></div></div>
	<div class="recipe"><p><strong>Meatballs:</strong> Mix.</p><p>Cook&nbsp;well.</p></div>
	</body></html>`)

	checks := map[string]any{
		"author":       "Claire Aldous",
		"title":        "Tikka Masala",
		"image":        "https://dish.co.nz/assets/curry.jpg",
		"yields":       "Serves: 4",
		"description":  "A quick curry.",
		"instructions": "Meatballs: Mix.\nCook well.",
	}
	for field, want := range checks {
		if got := p7s8Field(t, dishnzScraper, field, ctx); got != want {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}

	for _, field := range []string{"category", "cuisine", "ratings", "total_time"} {
		if got := p7s8Field(t, dishnzScraper, field, ctx); got != nil {
			t.Fatalf("%s = %#v, want nil", field, got)
		}
	}
}
