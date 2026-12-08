package sites

import (
	"reflect"
	"testing"
)

func TestTastelineIngredientsUseSpacedText(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<ul>
		<li class="Ingredient">16 cl gin <span>, Beefeater</span></li>
		<li class="Ingredient"> <strong>4</strong> <em>large</em> eggs </li>
	</ul>
	</body></html>`)
	got := tastelineIngredients(ctx)
	want := []string{"16 cl gin , Beefeater", "4 large eggs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
