package sites

import (
	"reflect"
	"testing"
)

func TestCulinaryHillIngredientsJoinTextAndStripGlyph(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<ul class="wprm-recipe-ingredients">
		<li class="wprm-recipe-ingredient">▢ <span>1</span> <span>cup</span><span>flour</span></li>
		<li class="wprm-recipe-ingredient">▢ 2 eggs</li>
	</ul>
	</body></html>`)
	got := culinaryHillIngredients(ctx)
	want := []string{"1 cup flour", "2 eggs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
