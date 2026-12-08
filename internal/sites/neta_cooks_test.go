package sites

import (
	"reflect"
	"testing"
)

func TestNetaCooksIngredientsSkipBoldHeadings(t *testing.T) {
	ctx := shard4Context(t, `<html><body>
<div class="wprm-recipe-ingredient">
  <span class="wprm-recipe-ingredient-name"><strong>Muffins dough</strong></span>
</div>
<div class="wprm-recipe-ingredient">
  <span class="wprm-recipe-ingredient-name">1 cup <strong>flour</strong></span>
</div>
<div class="wprm-recipe-ingredient">
  <span class="wprm-recipe-ingredient-name">2 <strong>eggs</strong>, beaten</span>
  <span class="wprm-recipe-ingredient-notes">room temperature</span>
</div>
<div class="wprm-recipe-ingredient">
  <span class="wprm-recipe-ingredient-amount">3 tbsp</span>
</div>
</body></html>`)

	got := shard4Field(t, netaCooksScraper, "ingredients", ctx)
	want := []string{"1 cup flour", "2 eggs , beaten room temperature"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
