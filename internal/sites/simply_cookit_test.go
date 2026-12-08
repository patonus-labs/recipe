package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestSimplyCookitIngredientGroupsOrderAndHeadings(t *testing.T) {
	ctx := testContext(t, `<html><body>
<ul class="recipe_ingredients">
	<li>Butter, zum Fetten</li>
	<li><h3>Für den Teig</h3></li>
	<li>200 g Mehl</li>
	<li>1 Prise Salz</li>
	<li><h3>Für die Füllung</h3></li>
	<li>2 Eier</li>
</ul>
</body></html>`)
	value, handled, err := simplyCookitIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"Butter, zum Fetten"}},
		{Ingredients: []string{"200 g Mehl", "1 Prise Salz"}, Purpose: "Für den Teig"},
		{Ingredients: []string{"2 Eier"}, Purpose: "Für die Füllung"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, want)
	}
}

func TestSimplyCookitIngredientGroupsKeepEmptyHeadingGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
<ul class="recipe_ingredients">
	<li><h3>Leer</h3></li>
	<li><h3>Gefüllt</h3></li>
	<li>1 Ei</li>
</ul>
</body></html>`)
	value, handled, err := simplyCookitIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	groups, ok := value.([]grouping.Group)
	if !ok || len(groups) != 2 {
		t.Fatalf("ingredient_groups = %#v", value)
	}
	if groups[0].Purpose != "Leer" || len(groups[0].Ingredients) != 0 {
		t.Fatalf("first group = %#v", groups[0])
	}
	if groups[1].Purpose != "Gefüllt" || !reflect.DeepEqual(groups[1].Ingredients, []string{"1 Ei"}) {
		t.Fatalf("second group = %#v", groups[1])
	}
}

func TestSimplyCookitIngredientsSkipHeadings(t *testing.T) {
	ctx := testContext(t, `<html><body>
<ul class="recipe_ingredients">
	<li><h3>Für den Teig</h3></li>
	<li>200 g <strong>Mehl</strong></li>
</ul>
</body></html>`)
	value, handled, err := simplyCookitScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, []string{"200 g Mehl"}) {
		t.Fatalf("ingredients = %#v", value)
	}
}

func TestSimplyCookitInstructionsClearNumberSpanWithoutMutatingDOM(t *testing.T) {
	ctx := testContext(t, `<html><body>
<ul class="recipe_steps">
	<li><span class="number">1</span>Mix <strong>well</strong>.</li>
	<li>Bake.</li>
</ul>
</body></html>`)
	value, handled, err := simplyCookitScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "Mix well.\nBake." {
		t.Fatalf("instructions = %#v", value)
	}
	if !ctx.DOM.Has("ul.recipe_steps span.number") {
		t.Fatal("instructions mutated the number span")
	}
}

func TestSimplyCookitInstructionsWithoutStepsIsUnavailable(t *testing.T) {
	if _, _, err := simplyCookitScraper.Fields["instructions"](testContext(t, `<html><body></body></html>`)); err == nil {
		t.Fatal("instructions error = nil, want unavailable")
	}
}
