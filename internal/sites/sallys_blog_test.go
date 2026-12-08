package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestSallysBlogIngredientsPreserveSpanText(t *testing.T) {
	ctx := shard4Context(t, sallysBlogHTML(`
<div class="`+sallysBlogIngredientListClass+`">
  <div class="`+sallysBlogIngredientClass+`">
    <span class="`+sallysBlogIngredientQuantityClass+`">20 g</span>
    <span class="`+sallysBlogIngredientTitleClass+`">Butter </span>
  </div>
</div>`))

	ingredients := shard4Field(t, sallysBlogScraper, "ingredients", ctx)
	wantIngredients := []string{"20 g Butter "}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	groups := shard4Field(t, sallysBlogScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{{Ingredients: wantIngredients}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestSallysBlogReturnsMultipleGroups(t *testing.T) {
	ctx := shard4Context(t, sallysBlogHTML(`
<div class="`+sallysBlogIngredientListClass+`">
  <div class="`+sallysBlogGroupTitleClass+`">Sauce</div>
  <div class="`+sallysBlogIngredientClass+`">
    <span class="`+sallysBlogIngredientQuantityClass+`">1</span>
    <span class="`+sallysBlogIngredientTitleClass+`">Butter</span>
  </div>
</div>
<div class="`+sallysBlogIngredientListClass+`">
  <div class="`+sallysBlogGroupTitleClass+`">Pasta</div>
  <div class="`+sallysBlogIngredientClass+`">
    <span class="`+sallysBlogIngredientQuantityClass+`">2</span>
    <span class="`+sallysBlogIngredientTitleClass+`">Noodles</span>
  </div>
</div>`))

	groups := shard4Field(t, sallysBlogScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"1 Butter"}, Purpose: "Sauce"},
		{Ingredients: []string{"2 Noodles"}, Purpose: "Pasta"},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}

func sallysBlogHTML(body string) string {
	return `<html><body>` + body + `</body></html>`
}
