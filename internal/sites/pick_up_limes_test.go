package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5PickUpLimesIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<h3 class="pt-3">Sauce</h3>
		<div class="ingredient-container"><span>1</span><span> cup</span></div>
		<h3 class="pt-3">To serve</h3>
		<div class="ingredient-container">salt</div>
	</body></html>`)

	ingredients := pickUpLimesIngredients(ctx)
	wantIngredients := []string{"1 cup", "salt"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := pickUpLimesIngredientGroups(ctx)
	wantGroups := []grouping.Group{
		{Purpose: "Sauce", Ingredients: []string{"1 cup"}},
		{Purpose: "To serve", Ingredients: []string{"salt"}},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestShard5PickUpLimesGroupsFallback(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="ingredient-container">1 cup flour</div>
	</body></html>`)
	groups := pickUpLimesIngredientGroups(ctx)
	want := []grouping.Group{{Purpose: "", Ingredients: []string{"1 cup flour"}}}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}
