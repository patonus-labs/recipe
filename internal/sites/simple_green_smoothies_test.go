package sites

import (
	"reflect"
	"testing"
)

func TestSimpleGreenSmoothiesIngredientsUsesFixedPartOrder(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-notes">frozen</span>
			<span class="wprm-recipe-ingredient-name">mango</span>
			<span class="wprm-recipe-ingredient-unit">cup</span>
			<span class="wprm-recipe-ingredient-amount">1</span>
		</li>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name">banana</span></li>
	</body></html>`)
	got := simpleGreenSmoothiesIngredients(ctx)
	want := []string{"1 cup mango frozen", "banana"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
