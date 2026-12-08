package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestEggsCaIngredientsJoinAmountAndName(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="ingredients__sections">
		<div class="ingredients__section">
			<h3 class="ingredients__sectionHeading">Brownies</h3>
			<div class="ingredient"><span class="ingredient__amount">1 cup</span><span class="ingredient__ingredient">flour</span></div>
			<div class="ingredient"><span class="ingredient__amount">2</span><span class="ingredient__ingredient">eggs</span></div>
		</div>
		<div class="ingredients__section">
			<h3 class="ingredients__sectionHeading">Icing</h3>
			<div class="ingredient"><span class="ingredient__amount">1/2 cup</span><span class="ingredient__ingredient">sugar</span></div>
		</div>
	</div>
	</body></html>`)
	got := eggsCaIngredients(ctx)
	want := []string{"1 cup flour", "2 eggs", "1/2 cup sugar"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestEggsCaIngredientGroupsBySection(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="ingredients__sections">
		<div class="ingredients__section">
			<h3 class="ingredients__sectionHeading">Brownies</h3>
			<div class="ingredient"><span class="ingredient__amount">1 cup</span> <span class="ingredient__ingredient">flour</span></div>
		</div>
		<div class="ingredients__section">
			<h3 class="ingredients__sectionHeading">Icing</h3>
			<div class="ingredient"><span class="ingredient__amount">1/2 cup</span> <span class="ingredient__ingredient">sugar</span></div>
		</div>
	</div>
	</body></html>`)
	value, handled, err := eggsCaIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "Brownies"},
		{Ingredients: []string{"1/2 cup sugar"}, Purpose: "Icing"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}

func TestEggsCaSimpleIngredientsFallback(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="ingredients__wrap--simple">
		<div class="ingredient"><span class="ingredient__amount">2</span> <span class="ingredient__ingredient">eggs</span></div>
	</div>
	</body></html>`)
	value, handled, err := eggsCaIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"2 eggs"}}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
