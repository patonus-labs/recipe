package sites

import (
	"reflect"
	"testing"
)

func TestJustOneCookbookIngredientsSkipsCheckboxSpan(t *testing.T) {
	ctx := mixed1NewContext(t, `<ul>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-checkbox-container"><label><span class="sr-only">▢ </span></label></span>
			<span class="wprm-recipe-ingredient-amount">2</span>
			<span class="wprm-recipe-ingredient-unit">cups</span>
			<span class="wprm-recipe-ingredient-name">rice</span>
			<span class="wprm-recipe-ingredient-notes">(rinsed)</span>
			<span class="wprm-dynamic-quantity">3</span>
		</li>
	</ul>`)
	got := justOneCookbookIngredients(ctx)
	want := []string{"2 cups rice (rinsed) 3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
