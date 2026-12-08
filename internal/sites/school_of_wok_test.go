package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

const schoolOfWokTestDiv = `flex flex-col gap-y-4 font-medium md:basis-1/2 xl:basis-2/5`

func TestSchoolOfWokCuisineTimeAndYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<p>Cuisine</p><div><p>Singaporean</p></div>
	<p>Time</p><p>45 mins</p>
	<p>Servings</p><p>2</p>
	</body></html>`)

	if got := p7s8Field(t, schoolOfWokScraper, "cuisine", ctx); got != "Singaporean" {
		t.Fatalf("cuisine = %#v", got)
	}
	if got := p7s8Field(t, schoolOfWokScraper, "total_time", ctx); got != 45 {
		t.Fatalf("total_time = %#v", got)
	}
	if got := p7s8Field(t, schoolOfWokScraper, "yields", ctx); got != "2 servings" {
		t.Fatalf("yields = %#v", got)
	}
}

func TestSchoolOfWokParagraphGroupsAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<section id="recipe-ingredients">
		<div class="`+schoolOfWokTestDiv+`">
			<p>400g chicken</p>
			<p><strong>The Marinade</strong></p>
			<p>2 teaspoons sesame oil</p>
			<p>1 teaspoon sugar</p>
			<p>&nbsp;</p>
		</div>
		<div class="`+schoolOfWokTestDiv+`">
			<p>1. Stir the sauce.</p>
			<p>• Fold in the rice.</p>
			<p>Bake until golden.</p>
			<p>&nbsp;</p>
		</div>
	</section>
	</body></html>`)

	groups := p7s8Field(t, schoolOfWokScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: []string{"400g chicken"}},
		{Ingredients: []string{"2 teaspoons sesame oil", "1 teaspoon sugar"}, Purpose: "The Marinade"},
	}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, wantGroups)
	}

	wantIngredients := []string{"400g chicken", "2 teaspoons sesame oil", "1 teaspoon sugar"}
	ingredients := p7s8Field(t, schoolOfWokScraper, "ingredients", ctx)
	if !reflect.DeepEqual(ingredients, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, wantIngredients)
	}

	wantInstructions := "Stir the sauce.\nFold in the rice.\nBake until golden."
	if got := p7s8Field(t, schoolOfWokScraper, "instructions", ctx); got != wantInstructions {
		t.Fatalf("instructions = %#v, want %#v", got, wantInstructions)
	}
}

func TestSchoolOfWokListFallbackGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<section id="recipe-ingredients">
		<div class="`+schoolOfWokTestDiv+`">
			<h3>Ingredients</h3>
			<ul><li>400g chicken</li></ul>
			<h3>The Marinade</h3>
			<ul><li>2 teaspoons sesame oil</li><li>1 teaspoon sugar</li></ul>
		</div>
	</section>
	</body></html>`)

	groups := p7s8Field(t, schoolOfWokScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"400g chicken"}},
		{Ingredients: []string{"2 teaspoons sesame oil", "1 teaspoon sugar"}, Purpose: "The Marinade"},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", groups, want)
	}
}

func TestSchoolOfWokContentFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1>Simple Chicken and Rice</h1>
	<img alt="recipe" src="https://cdn.example.test/chicken.jpg">
	<p class="mb-2 pb-4 border-b border-b-white xl:text-lg">A quicker Hainanese chicken rice.</p>
	</body></html>`)

	checks := map[string]any{
		"title":       "Simple Chicken and Rice",
		"author":      "School of Wok",
		"site_name":   "School of Wok",
		"image":       "https://cdn.example.test/chicken.jpg",
		"description": "A quicker Hainanese chicken rice.",
	}
	for field, want := range checks {
		if got := p7s8Field(t, schoolOfWokScraper, field, ctx); got != want {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}
}
