package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestCleanEatingKitchenIngredientsSkipHeadings(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="tasty-recipes-ingredients"><ul>
		<li><strong>For the dough:</strong></li>
		<li>1 cup flour</li>
		<li>2 <em>large</em> eggs</li>
		<li><strong>For the sauce:</strong></li>
		<li>1 cup milk</li>
	</ul></div>
	</body></html>`)
	got := cleanEatingKitchenIngredients(ctx)
	want := []string{"1 cup flour", "2 large eggs", "1 cup milk"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestCleanEatingKitchenIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Cake",
	 "recipeIngredient":["For the dough:","1 cup flour","For the sauce:","1 cup milk"],"recipeInstructions":[]}
	</script></head><body>
	<div class="tasty-recipes-ingredients"><ul>
		<li><strong>For the dough:</strong></li>
		<li>1 cup flour</li>
		<li><strong>For the sauce:</strong></li>
		<li>1 cup milk</li>
	</ul></div>
	</body></html>`)
	value, handled, err := cleanEatingKitchenIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "For the dough:"},
		{Ingredients: []string{"1 cup milk"}, Purpose: "For the sauce:"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
