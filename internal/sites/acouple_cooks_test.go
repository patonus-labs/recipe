package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestACoupleCooksIngredientGroupsUseSiteIngredients(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Pancakes",
	 "recipeIngredient":["1 cup flour","2 eggs","1 tbsp butter"],"recipeInstructions":[]}
	</script></head><body>
	<div class="tasty-recipes-ingredients-body">
		<p><b>Dough</b></p>
		<ul><li>1 cup flour</li><li>2 eggs</li></ul>
		<p><b>Filling</b></p>
		<ul><li>1 tbsp butter</li></ul>
	</div>
	</body></html>`)
	value, handled, err := aCoupleCooksIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour", "2 eggs"}, Purpose: "Dough"},
		{Ingredients: []string{"1 tbsp butter"}, Purpose: "Filling"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
