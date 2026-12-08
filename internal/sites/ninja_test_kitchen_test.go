package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestNinjaTestKitchenIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="single-ingredients__group" data-unit="metric">
  <div class="single-ingredients__item"><ul class="single-ingredients__list"><li>220g Dough</li></ul></div>
</div>
<div class="single-ingredients__group" data-unit="imperial">
  <div class="single-ingredients__item">
    <h4 class="single-ingredients__title">For the base</h4>
    <ul class="single-ingredients__list">
      <li><span class="font-weight-semi-bold">7oz</span> Dough, room  temperature</li>
      <li>Handful basil</li>
    </ul>
  </div>
  <div class="single-ingredients__item">
    <h4 class="single-ingredients__title">For the top</h4>
    <ul class="single-ingredients__list">
      <li><span class="font-weight-semi-bold">2oz</span> Cheese</li>
    </ul>
  </div>
</div>
</body></html>`)

	ingredients := shard4Field(t, ninjaTestKitchenScraper, "ingredients", ctx)
	wantIngredients := []string{"7oz Dough, room  temperature", "Handful basil", "2oz Cheese"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	ctx.Ingredients = wantIngredients
	groups := shard4Field(t, ninjaTestKitchenScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"7oz Dough, room  temperature", "Handful basil"}, Purpose: "For the base"},
		{Ingredients: []string{"2oz Cheese"}, Purpose: "For the top"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestNinjaTestKitchenInstructionsStripsNumericPrefix(t *testing.T) {
	ctx := testContext(t, `<html><body><ul class="single-method__method">
<li><p>1. Mix the dough.</p></li>
<li><p>Bake until golden.</p></li>
</ul></body></html>`)

	got := shard4Field(t, ninjaTestKitchenScraper, "instructions", ctx)
	want := "Mix the dough.\nBake until golden."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestNinjaTestKitchenEquipmentAndKeywords(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="single-hero__title"><h6><a href="https://example.com/recipe_cat/dinner/">Dinner</a></h6></div>
<ul class="products-list"><li class="product"><div class="name-container"><h3> Pizza Oven </h3></div></li></ul>
</body></html>`)

	equipment := shard4Field(t, ninjaTestKitchenScraper, "equipment", ctx)
	if !reflect.DeepEqual(equipment, []string{"Pizza Oven"}) {
		t.Fatalf("equipment = %#v", equipment)
	}
	keywords := shard4Field(t, ninjaTestKitchenScraper, "keywords", ctx)
	if !reflect.DeepEqual(keywords, []string{"Dinner"}) {
		t.Fatalf("keywords = %#v", keywords)
	}
}
