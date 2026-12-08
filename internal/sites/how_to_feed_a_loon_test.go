package sites

import (
	"reflect"
	"testing"
)

func TestHowToFeedALoonIngredientsUsesFixedPartOrder(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-notes">notes</span>
			<span class="wprm-recipe-ingredient-name">sugar</span>
			<span class="wprm-recipe-ingredient-unit">cup</span>
			<span class="wprm-recipe-ingredient-amount">2</span>
		</li>
		<li class="wprm-recipe-ingredient"><span class="wprm-recipe-ingredient-name">salt</span></li>
	</body></html>`)
	got := howToFeedALoonIngredients(ctx)
	want := []string{"2 cup sugar notes", "salt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
