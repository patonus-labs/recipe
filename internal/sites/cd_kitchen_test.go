package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5CdKitchenIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body><p class="ml-30">
		<span itemprop="recipeIngredient">2 eggs</span><br>
		<span itemprop="recipeIngredient"> <span class="uline big2"><br>Seasoning</span></span><br>
		<span itemprop="recipeIngredient">1 tsp salt</span>
	</p></body></html>`)

	ingredients := cdKitchenIngredients(ctx)
	wantIngredients := []string{"2 eggs", "1 tsp salt"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := cdKitchenIngredientGroups(ctx)
	wantGroups := []grouping.Group{
		{Purpose: "", Ingredients: []string{"2 eggs"}},
		{Purpose: "Seasoning", Ingredients: []string{"1 tsp salt"}},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}
