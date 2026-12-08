package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestEditionsLarousseFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="Ingredients"><h2>Dough</h2><div class="Contents">
		<p>2 cups flour</p><p> 1 egg </p>
	</div></div>
	<div class="Ingredients"><h2>Topping</h2><ul><li>1 cup sugar</li></ul></div>
	<div class="Equipment"><div class="Contents">
		<p>Oven</p><p>Oven </p><p> Bowl </p><p></p>
	</div></div>
	<div class="Step"><h2>Step</h2><div class="Contents">
		<p>* Mix.</p><p>Bake.</p><p></p>
	</div></div>
	<div class="Step"><div class="Contents"> Serve. </div></div>
	</body></html>`)

	check := func(field string) any {
		t.Helper()
		fn := editionsLarousseScraper.Fields[field]
		if fn == nil {
			t.Fatalf("missing field %q", field)
		}
		value, handled, err := fn(ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		return value
	}

	if got := check("author"); got != "Larousse" {
		t.Fatalf("author = %#v", got)
	}
	ingredients := check("ingredients")
	wantIngredients := []string{"2 cups flour", "1 egg", "1 cup sugar"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
	equipment := check("equipment")
	wantEquipment := []string{"Oven", "Bowl"}
	if !reflect.DeepEqual(equipment, wantEquipment) {
		t.Fatalf("equipment = %#v, want %#v", equipment, wantEquipment)
	}
	if got := check("instructions"); got != "Mix.\nBake.\nServe." {
		t.Fatalf("instructions = %#v", got)
	}

	ctx.Ingredients = wantIngredients
	groups := check("ingredient_groups")
	wantGroups := []grouping.Group{
		{Ingredients: []string{"2 cups flour", "1 egg"}, Purpose: "Dough"},
		{Ingredients: []string{"1 cup sugar"}, Purpose: "Topping"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, wantGroups)
	}
}
