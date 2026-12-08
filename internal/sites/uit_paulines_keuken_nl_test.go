package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestUitPaulinesKeukenNLFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<article class="single-recipe">
		<section class="text"><p>Description <strong>one</strong>.</p><p>More.</p></section>
		<section class="more-content text"><p>Other.</p></section>
	</article>
	<section id="ingredienten">
		<h2>Ingrediënten A</h2><ul><li>1 egg</li><li>2 cups flour</li></ul>
		<h2>Ingrediënten B</h2><ul><li>1 cup sugar</li></ul>
	</section>
	<div class="preparation-list"><ol><li><p>Mix.</p></li><li><p>Bake.</p></li></ol></div>
	</body></html>`)

	check := func(field string) any {
		t.Helper()
		fn := uitPaulinesKeukenNLScraper.Fields[field]
		if fn == nil {
			t.Fatalf("missing field %q", field)
		}
		value, handled, err := fn(ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		return value
	}

	if got := check("description"); got != "Description one." {
		t.Fatalf("description = %#v", got)
	}
	ingredients := check("ingredients")
	wantIngredients := []string{"1 egg", "2 cups flour", "1 cup sugar"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
	if got := check("instructions"); got != "Mix.\nBake." {
		t.Fatalf("instructions = %#v", got)
	}

	ctx.Ingredients = wantIngredients
	groups := check("ingredient_groups")
	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 egg", "2 cups flour"}, Purpose: "Ingrediënten A"},
		{Ingredients: []string{"1 cup sugar"}, Purpose: "Ingrediënten B"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, wantGroups)
	}
}
