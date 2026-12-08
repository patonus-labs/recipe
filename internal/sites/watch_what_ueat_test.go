package sites

import (
	"reflect"
	"testing"
)

func TestWatchWhatUEatIngredientsAssembleParts(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<ul>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-amount">1</span>
			<span class="wprm-recipe-ingredient-unit">cup</span>
			<span class="wprm-recipe-ingredient-name"><strong>flour</strong> (all-purpose)</span>
			<span class="wprm-recipe-ingredient-notes">sifted</span>
			<span class="unrelated">ignored</span>
		</li>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-name">salt</span>
		</li>
	</ul>
	</body></html>`)
	got := watchWhatUEatIngredients(ctx)
	want := []string{"1 cup flour(all-purpose) sifted", "salt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
