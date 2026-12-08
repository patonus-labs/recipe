package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5VelocidadCucharaIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="ERSIngredients"><ul>
		<li class="ingredient"><strong>Para el sofrito:</strong></li>
		<li class="ingredient">1 <b>cebolla</b></li>
		<li class="ingredient">2 dientes de ajo</li>
	</ul></div></body></html>`)

	ingredients := velocidadCucharaIngredients(ctx)
	wantIngredients := []string{"1 cebolla", "2 dientes de ajo"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := velocidadCucharaIngredientGroups(ctx)
	wantGroups := []grouping.Group{
		{Purpose: "Para el sofrito", Ingredients: []string{"1 cebolla", "2 dientes de ajo"}},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestShard5VelocidadCucharaGroupsFallback(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="ERSIngredients"><ul>
		<li class="ingredient">1 cebolla</li>
	</ul></div></body></html>`)
	groups := velocidadCucharaIngredientGroups(ctx)
	want := []grouping.Group{{Purpose: "", Ingredients: []string{"1 cebolla"}}}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}
