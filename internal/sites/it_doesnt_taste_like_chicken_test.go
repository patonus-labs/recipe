package sites

import (
	"reflect"
	"testing"
)

func TestItDoesntTasteLikeChickenIngredients(t *testing.T) {
	ctx := mixed1NewContext(t, `<ul class="wprm-recipe-ingredients">
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-amount">½</span>
			<span class="wprm-recipe-ingredient-unit">cup</span>
			<span class="wprm-recipe-ingredient-name">flour</span>
			<span class="wprm-recipe-ingredient-notes">sifted</span>
		</li>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-name">salt</span>
		</li>
	</ul>`)
	got := itDoesntTasteLikeChickenIngredients(ctx)
	want := []string{"1/2 cup flour (sifted)", "salt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
