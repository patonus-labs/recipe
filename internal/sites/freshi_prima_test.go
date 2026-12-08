package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestFreshiPrimaYieldsUsesPersonPoint(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-main-points-molecule">
		<div class="main-point"><i class="i-clock"></i> 45 minut</div>
		<div class="main-point"><i class="i-person"></i> 4 porce</div>
	</div>
	</body></html>`)
	value, handled, err := freshiPrimaYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "4 servings" {
		t.Fatalf("yields = %#v, want %q", value, "4 servings")
	}
}

func TestFreshiPrimaSingleBoxUsesDefaultGrouping(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
	 "recipeIngredient":["1 cup flour","2 eggs"],"recipeInstructions":[]}
	</script></head><body>
	<div class="ingredients-box"><h3>Dough</h3><ul><li>1 cup flour</li><li>2 eggs</li></ul></div>
	</body></html>`)
	value, handled, err := freshiPrimaIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"1 cup flour", "2 eggs"}}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}

func TestFreshiPrimaMultipleBoxesUseHeadings(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
	 "recipeIngredient":["1 cup flour","1 cup milk"],"recipeInstructions":[]}
	</script></head><body>
	<div class="ingredients-box"><h3>Dough</h3><ul><li>1 cup flour</li></ul></div>
	<div class="ingredients-box"><h3>Sauce</h3><ul><li>1 cup milk</li></ul></div>
	</body></html>`)
	value, handled, err := freshiPrimaIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "Dough"},
		{Ingredients: []string{"1 cup milk"}, Purpose: "Sauce"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
