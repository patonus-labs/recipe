package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestEssenUndTrinkenIngredientGroups(t *testing.T) {
	ctx := shard4Context(t, `<html><body>
<x-portions class="recipe-ingredients__list">
  <div class="recipe-ingredients__separator"><p>Tomaten-Salsa</p></div>
  <x-beautify-number>500</x-beautify-number>
  <p class="recipe-ingredients__label"><span>g</span><span>g</span><span>Tomaten</span></p>
  <div class="recipe-ingredients__separator"><p>Rumpsteak</p></div>
  <x-beautify-number>2</x-beautify-number>
  <p class="recipe-ingredients__label"><span></span><span>Rumpsteak</span></p>
</x-portions>
</body></html>`)

	ingredients := shard4Field(t, essenUndTrinkenScraper, "ingredients", ctx)
	wantIngredients := []string{"500 g g Tomaten", "2 Rumpsteak"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := shard4Field(t, essenUndTrinkenScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"500 g g Tomaten"}, Purpose: "Tomaten-Salsa"},
		{Ingredients: []string{"2 Rumpsteak"}, Purpose: "Rumpsteak"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestEssenUndTrinkenGroupsFallBackWithoutSeparators(t *testing.T) {
	ctx := shard4Context(t, `<html><body>
<x-portions class="recipe-ingredients__list">
  <x-beautify-number>1</x-beautify-number>
  <p class="recipe-ingredients__label"><span>Ei</span></p>
</x-portions>
</body></html>`)

	groups := shard4Field(t, essenUndTrinkenScraper, "ingredient_groups", ctx)
	want := []grouping.Group{{Ingredients: []string{"1 Ei"}}}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}
