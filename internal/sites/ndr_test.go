package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestNdrDropsZutatenPurpose(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Soup",
	 "recipeIngredient":["1 carrot","1 onion"],"recipeInstructions":[]}
	</script></head><body>
	<h2>Zutaten:</h2><div class="ingredient">1 carrot</div>
	<h2>Für die Sauce:</h2><div class="ingredient">1 onion</div>
	</body></html>`)
	value, handled, err := ndrIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 carrot"}},
		{Ingredients: []string{"1 onion"}, Purpose: "Für die Sauce:"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}

func TestNdrInstructionsStopAtNutrition(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<p>First</p>
	<p>Mix <em>well</em>.</p>
	<h2>Nährwerte pro Portion</h2>
	<p>Ignored</p>
	</body></html>`)
	value, handled, err := ndrInstructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "First\nMix\nwell\n."
	if value != want {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
}
