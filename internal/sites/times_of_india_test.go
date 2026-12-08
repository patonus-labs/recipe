package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestTimesOfIndiaIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Toast",
	 "recipeIngredient":["1 slice bread","1 tbsp butter","1 egg"]}
	</script></head><body>
	<div id="ingredata">
		<ul data-convert>
			<li><label class="clearfix">1 slice bread</label></li>
			<li><label class="clearfix">1 tbsp butter</label></li>
		</ul>
		<div class="specialingrs"><span>For the topping</span></div>
		<ul data-convert>
			<li><label class="clearfix">1 egg</label></li>
		</ul>
	</div>
	</body></html>`)
	ingredients, handled, err := timesOfIndiaScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	wantIngredients := []string{"1 slice bread", "1 tbsp butter", "1 egg"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	value, handled, err := timesOfIndiaScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 slice bread", "1 tbsp butter"}, Purpose: ""},
		{Ingredients: []string{"1 egg"}, Purpose: "For the topping"},
	}
	if !reflect.DeepEqual(value, wantGroups) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, wantGroups)
	}
}
