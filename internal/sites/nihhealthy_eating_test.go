package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestNIHHealthyEatingSingleHeadingGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div id="ingredients"><table>
		<tr><td><p>1 C strawberries</p></td></tr>
		<tr><td><p>1 C pineapple</p></td></tr>
		<tr><td><p>Recipe Cards: 4" x 6"</p></td></tr>
		<tr><td><h4>For dip:</h4><p>¼ C yogurt<br>
1 Tbsp honey</p></td></tr>
	</table></div>
	</body></html>`)

	groups := p7s8Field(t, nIHHealthyEatingScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"¼ C yogurt", "1 Tbsp honey"}, Purpose: "For dip:"},
		{Ingredients: []string{"1 C strawberries", "1 C pineapple"}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, want)
	}

	wantIngredients := []string{"¼ C yogurt", "1 Tbsp honey", "1 C strawberries", "1 C pineapple"}
	ingredients := p7s8Field(t, nIHHealthyEatingScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}
}

func TestNIHHealthyEatingMultipleHeadingGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div id="ingredients"><table>
		<tr><td><h4>For dip:</h4><p>yogurt<br>
honey</p></td></tr>
		<tr><td><h4>For base:</h4><p>fruit</p></td></tr>
	</table></div>
	</body></html>`)

	groups := p7s8Field(t, nIHHealthyEatingScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"yogurt", "honey"}, Purpose: "For dip:"},
		{Ingredients: []string{"fruit"}, Purpose: "For base:"},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, want)
	}
}

func TestNIHHealthyEatingNutrientsPairs(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div id="nutrition_info"><table>
		<tr><td></td><td> calories </td><td> 71 </td></tr>
		<tr><td>Total fat</td><td>0 g</td></tr>
		<tr><td>Percent Daily Values are based on a 2,000 calorie diet.</td></tr>
	</table></div>
	</body></html>`)

	want := map[string]string{"calories": "71", "Total fat": "0 g"}
	got := p7s8Field(t, nIHHealthyEatingScraper, "nutrients", ctx)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}
}

func TestNIHHealthyEatingTimesAndYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<table class="recipe_time_table">
		<tr><th>Prep time</th><th>Cook time</th><th>Yields</th><th>Serving Size</th></tr>
		<tr><td>15 minutes</td><td>0 minutes</td><td>4 servings</td><td>2 skewers</td></tr>
	</table>
	</body></html>`)

	if got := p7s8Field(t, nIHHealthyEatingScraper, "prep_time", ctx); got != 15 {
		t.Fatalf("prep_time = %#v", got)
	}
	if got := p7s8Field(t, nIHHealthyEatingScraper, "cook_time", ctx); got != nil {
		t.Fatalf("cook_time = %#v, want nil", got)
	}
	if got := p7s8Field(t, nIHHealthyEatingScraper, "total_time", ctx); got != 15 {
		t.Fatalf("total_time = %#v", got)
	}
	if got := p7s8Field(t, nIHHealthyEatingScraper, "yields", ctx); got != "4 servings" {
		t.Fatalf("yields = %#v", got)
	}
}

func TestNIHHealthyEatingContentFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1> Fruit Skewers </h1>
	<p class="recipe_detail_subtext"> Tangy fruit </p>
	<img class="recipe_image" src="/images/fruit.jpg">
	<div id="recipe_directions">
		<div class="steptext"> Thread the fruit. </div>
		<div class="steptext"> Serve with dip. </div>
	</div>
	</body></html>`)

	checks := map[string]any{
		"title":        "Fruit Skewers",
		"description":  "Tangy fruit",
		"image":        "https://healthyeating.nhlbi.nih.gov/images/fruit.jpg",
		"instructions": "Thread the fruit.\nServe with dip.",
		"site_name":    "National Heart, Lung and Blood Institute",
	}
	for field, want := range checks {
		if got := p7s8Field(t, nIHHealthyEatingScraper, field, ctx); got != want {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}
}
