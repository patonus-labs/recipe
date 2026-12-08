package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestRussianFoodIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
<table class="ingr">
<tr class="ingr_tr_0"><td><span>For the dough:</span></td></tr>
<tr class="ingr_tr_1"><td><span>Flour - 2 cups</span></td></tr>
<tr class="ingr_tr_0"><td><span>*</span></td></tr>
<tr class="ingr_tr_1"><td><span>For the top:</span></td></tr>
<tr class="ingr_tr_0"><td><span>Cheese</span></td></tr>
</table>
</body></html>`)

	ingredients := shard4Field(t, russianFoodScraper, "ingredients", ctx)
	wantIngredients := []string{"Flour - 2 cups", "Cheese"}
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
	groups := shard4Field(t, russianFoodScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"Flour - 2 cups"}, Purpose: "For the dough"},
		{Ingredients: []string{"Cheese"}, Purpose: "For the top"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}
}

func TestRussianFoodAuthorTitleAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
<h1> Pizza <small>in a pan</small> </h1>
<div class="sub_info"><div class="user_date"><a>Sasha <b>Lexi</b></a></div></div>
<div class="step_n"><p>First step.</p></div>
<div class="step_n"></div>
<div class="step_n"><p>Second step.</p></div>
</body></html>`)

	if got := shard4Field(t, russianFoodScraper, "author", ctx); got != "Sasha Lexi" {
		t.Fatalf("author = %#v", got)
	}
	if got := shard4Field(t, russianFoodScraper, "title", ctx); got != "Pizza in a pan" {
		t.Fatalf("title = %#v", got)
	}
	if got := shard4Field(t, russianFoodScraper, "instructions", ctx); got != "First step.\nSecond step." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestRussianFoodAuthorFallback(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	if got := shard4Field(t, russianFoodScraper, "author", ctx); got != "RussianFood" {
		t.Fatalf("author = %#v", got)
	}
}
