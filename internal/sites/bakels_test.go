package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func bakelsField(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := bakelsScraper.Fields[field]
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

func TestBakelsIngredientsSkipHeadings(t *testing.T) {
	ctx := testContext(t, `<html><body><div id="tab-ingredients_1">
<div class="row row-group">
	<div class="col text-xs-left"><span class="group-label">Group 1</span></div>
	<div class="col text-xs-left"><span class="sr-only">Ingredient</span></div>
	<div class="col text-xs-left">Flour</div>
	<div class="col text-xs-left"><a href="#">Water</a></div>
</div>
<div class="row row-group">
	<div class="col text-xs-left">Group 2 mixture</div>
</div>
</div></body></html>`)
	want := []string{"Flour", "Water"}
	if got := bakelsField(t, "ingredients", ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v", got)
	}
}

func TestBakelsIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><body><div id="tab-ingredients_1">
<div class="row row-group">
	<div class="col text-xs-left"><span class="group-label">Group Cookies</span></div>
	<div class="col text-xs-left"><span class="sr-only">Ingredient</span></div>
	<div class="col text-xs-left">Vanilla mix</div>
	<div class="col text-xs-left">Butter</div>
</div>
<div class="row row-group">
	<div class="col text-xs-left"><span class="group-label">Group Assembly</span></div>
	<div class="col text-xs-left"><span class="sr-only">Ingredient</span></div>
	<div class="col text-xs-left">Dark chocolate</div>
</div>
</div></body></html>`)
	ctx.Ingredients = []string{"Vanilla mix", "Butter", "Dark chocolate"}
	value, handled, err := bakelsScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"Vanilla mix", "Butter"}, Purpose: "Group Cookies"},
		{Ingredients: []string{"Dark chocolate"}, Purpose: "Group Assembly"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("groups = %#v", value)
	}

	single := testContext(t, `<html><body><div id="tab-ingredients_1">
<div class="row row-group">
	<div class="col text-xs-left"><span class="group-label">Group 1</span></div>
	<div class="col text-xs-left"><span class="sr-only">Ingredient</span></div>
	<div class="col text-xs-left">Flour</div>
	<div class="col text-xs-left">Water</div>
</div>
</div></body></html>`)
	single.Ingredients = []string{"Flour", "Water"}
	value, handled, err = bakelsScraper.Fields["ingredient_groups"](single)
	if err != nil || !handled {
		t.Fatalf("single group: handled=%v err=%v", handled, err)
	}
	want = []grouping.Group{{Ingredients: []string{"Flour", "Water"}, Purpose: ""}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("single group = %#v", value)
	}
}

func TestBakelsInstructionsStripStepNumbers(t *testing.T) {
	ctx := testContext(t, `<html><body><div id="tab-method_1"><p>
1. Mix the dough.<br>
2. Bake for 20 minutes.<br>
Yield: 4 rolls</p></div></body></html>`)
	want := "Mix the dough.\nBake for 20 minutes.\nYield: 4 rolls"
	if got := bakelsField(t, "instructions", ctx); got != want {
		t.Fatalf("instructions = %#v", got)
	}
	withoutParagraph := testContext(t, `<html><body><div id="tab-method_1"><ol><li>Mix.</li></ol></div></body></html>`)
	if got := bakelsField(t, "instructions", withoutParagraph); got != nil {
		t.Fatalf("instructions without p = %#v", got)
	}
}

func TestBakelsCategoryRequiresExactHeading(t *testing.T) {
	ctx := testContext(t, `<html><body>
<h4><i class="icon"></i> Category</h4>
<h4>Category</h4>
<p><a href="/recipe-category/bakery/"> Bakery </a></p>
</body></html>`)
	if got := bakelsField(t, "category", ctx); got != " Bakery " {
		t.Fatalf("category = %#v", got)
	}
	missing := testContext(t, `<html><body><h4>Occasion</h4><p>Autumn</p></body></html>`)
	if got := bakelsField(t, "category", missing); got != "" {
		t.Fatalf("missing category = %#v", got)
	}
}
