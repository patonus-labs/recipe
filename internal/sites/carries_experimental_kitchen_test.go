package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestCarriesExperimentalKitchenEquipmentFindsEquipmentList(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h4>Other list</h4>
	<ul class="wprm-recipe-ingredients"><li>Ignore me</li></ul>
	<h4>Equipment Needed</h4>
	<h4>Unrelated heading</h4>
	<ul class="wprm-recipe-ingredients">
		<li> Oven* </li>
		<li>Bowl</li>
	</ul>
	</body></html>`)
	got := carriesExperimentalKitchenEquipment(ctx)
	want := []string{"Oven*", "Bowl"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}

func TestCarriesExperimentalKitchenIngredientGroupsSkipEquipment(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="wprm-recipe-ingredient-group">
		<h4 class="wprm-recipe-ingredient-group-name">For the Chicken</h4>
		<ul>
			<li class="wprm-recipe-ingredient">
				<span class="wprm-recipe-ingredient-amount">2</span>
				<span class="wprm-recipe-ingredient-unit">cups</span>
				<span class="wprm-recipe-ingredient-name"> flour </span>
				<span class="wprm-recipe-ingredient-notes">sifted</span>
			</li>
		</ul>
	</div>
	<div class="wprm-recipe-ingredient-group">
		<h4 class="wprm-recipe-ingredient-group-name">Equipment Needed</h4>
		<ul><li class="wprm-recipe-ingredient">Oven</li></ul>
	</div>
	</body></html>`)
	got := carriesExperimentalKitchenIngredientGroups(ctx)
	want := []grouping.Group{{Purpose: "For the Chicken", Ingredients: []string{"2 cups flour sifted"}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestCarriesExperimentalKitchenIngredientGroupsFallBackToSiteIngredients(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Toast",
		 "recipeIngredient":["2 slices bread"]}
	</script></head><body><p>No WPRM groups.</p></body></html>`)
	got := carriesExperimentalKitchenIngredientGroups(ctx)
	// The fallback calls the site's own ingredients method, which only reads a
	// WPRM container, rather than the schema ingredients.
	want := []grouping.Group{{Ingredients: []string{}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}
