package sites

import (
	"reflect"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func p6s3Field(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
	t.Helper()
	fn := scraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("field %q was not handled", field)
	}
	return value
}

func TestChefniniTitleYieldsAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><head><title>Soup - chefNini</title></head><body>
	<h3 itemprop="recipeYield">Pour 4 personnes :</h3>
	<div itemprop="recipeInstructions">
		<p>Step one</p>
		<p>Step <b>two</b></p>
		<p>   </p>
	</div>
	</body></html>`)

	if got := p6s3Field(t, chefniniScraper, "title", ctx); got != "Soup" {
		t.Fatalf("title = %q", got)
	}
	if got := p6s3Field(t, chefniniScraper, "yields", ctx); got != "4 servings" {
		t.Fatalf("yields = %q", got)
	}
	want := "Step one\nStep two"
	if got := p6s3Field(t, chefniniScraper, "instructions", ctx); got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestChefniniTitleWithoutSuffix(t *testing.T) {
	ctx := testContext(t, `<html><head><title>Plain title</title></head><body></body></html>`)
	if got := p6s3Field(t, chefniniScraper, "title", ctx); got != "Plain title" {
		t.Fatalf("title = %q", got)
	}
}

func TestALittleBitYummyIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="ingredients-tab-content">
		<div>
			<b class="ingredient-unit-display" data-primary-amount="1" data-primary-unit="cup" data-secondary-amount="240" data-secondary-unit="ml"></b>
			<span class="ingredient-name-display">flour</span>
		</div>
		<div>
			<b class="ingredient-unit-display" data-primary-amount="2" data-primary-unit="tbsp"></b>
			<span class="ingredient-name-display">olive oil</span>
		</div>
		<div>
			<b class="ingredient-unit-display" data-primary-amount="1" data-primary-unit="cup" data-secondary-amount="240" data-secondary-unit="ml"></b>
			<span class="ingredient-name-display">flour</span>
		</div>
		<div><b class="ingredient-unit-display" data-primary-amount="3"></b></div>
	</div>
	</body></html>`)

	want := []string{"1 cup (240 ml) flour", "2 tbsp olive oil"}
	got := p6s3Field(t, aLittleBitYummyScraper, "ingredients", ctx)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestALittleBitYummyNutrients(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-nutrition">
		<div class="nutrition-tab-content">
			<div class="nutrition-block"><span class="nutrition-name">Calories</span><span class="nutrition-weight">454 kcal</span></div>
			<div class="nutrition-block"><span class="nutrition-name">Total Fat</span><span class="nutrition-weight">15.7g</span></div>
			<div class="nutrition-block"><span class="nutrition-name">Salt</span><span class="nutrition-weight">1.4g</span></div>
			<div class="nutrition-block"><span class="nutrition-name">Iron</span><span class="nutrition-weight">7mg</span></div>
		</div>
	</div>
	</body></html>`)

	want := map[string]string{
		"calories":      "454",
		"fatContent":    "15.7",
		"sodiumContent": "1.4",
		"iron":          "7",
	}
	got := p6s3Field(t, aLittleBitYummyScraper, "nutrients", ctx)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}
}

func TestALittleBitYummyTimes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-meta">
		<span>PREP IN <span>10 MIN</span></span>
		<span>COOKS IN <span>30 MIN</span></span>
	</div>
	</body></html>`)

	if got := p6s3Field(t, aLittleBitYummyScraper, "prep_time", ctx); got != 10 {
		t.Fatalf("prep_time = %v", got)
	}
	if got := p6s3Field(t, aLittleBitYummyScraper, "cook_time", ctx); got != 30 {
		t.Fatalf("cook_time = %v", got)
	}
	if got := p6s3Field(t, aLittleBitYummyScraper, "total_time", ctx); got != 40 {
		t.Fatalf("total_time = %v", got)
	}
}

func TestALittleBitYummyIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="ingredients-tab-content">
		<h4 class="highlighted">Base</h4>
		<div><b class="ingredient-unit-display"></b><span class="ingredient-name-display">flour</span></div>
		<h4 class="highlighted">Topping</h4>
		<div><b class="ingredient-unit-display"></b><span class="ingredient-name-display">oil</span></div>
	</div>
	</body></html>`)
	ctx.Ingredients = []string{"1 cup flour", "2 tbsp oil"}

	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}, Purpose: "Base"},
		{Ingredients: []string{"2 tbsp oil"}, Purpose: "Topping"},
	}
	got := p6s3Field(t, aLittleBitYummyScraper, "ingredient_groups", ctx)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredient_groups = %#v, want %#v", got, want)
	}
}

func TestOneSevenSevenMilkStreetIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="RecipeBodyContent_sidebarContent__x">
		<ul>
			<li class="ItemLabelList_item RecipeBodyContent_ingredientSectionHeadingItemContainer">
				<div><span class="LineHeading_title">For the cake:</span></div>
			</li>
			<li><p><span>1</span> cup <span>flour</span></p></li>
			<li><p>Story about this recipe</p></li>
			<li><p>2 eggs</p></li>
		</ul>
	</div>
	</body></html>`)

	want := []string{"1 cup flour", "2 eggs"}
	got := p6s3Field(t, oneSevenSevenMilkStreetScraper, "ingredients", ctx)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestOneSevenSevenMilkStreetInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="RecipeBodyContent_instructions__x">
		<div><p>Mix the batter.</p></div>
		<div><p>Mix the batter.</p></div>
		<div><p>Bake <span>until golden</span>.</p></div>
	</div>
	</body></html>`)

	want := "Mix the batter.\nBakeuntil golden."
	if got := p6s3Field(t, oneSevenSevenMilkStreetScraper, "instructions", ctx); got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestOneSevenSevenMilkStreetYieldsAndTimes(t *testing.T) {
	ctx := testContext(t, `<html><body><ul>
		<li>MakesMakes 12 to 16 pieces</li>
		<li>Cook Time1 hour 10 minutes</li>
		<li>Active time plus cooling20 minutes active, plus cooling</li>
	</ul></body></html>`)

	if got := p6s3Field(t, oneSevenSevenMilkStreetScraper, "yields", ctx); got != "16 pieces" {
		t.Fatalf("yields = %v", got)
	}
	if got := p6s3Field(t, oneSevenSevenMilkStreetScraper, "total_time", ctx); got != 70 {
		t.Fatalf("total_time = %v", got)
	}
	if got := p6s3Field(t, oneSevenSevenMilkStreetScraper, "prep_time", ctx); got != 20 {
		t.Fatalf("prep_time = %v", got)
	}
}

func TestVeganSocietyAuthorAndContentLists(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h2>Ingredients</h2>
	<ul><li>1 banana</li><li>1 tbsp oil</li></ul>
	<h3>Method</h3>
	<ol><li>Mash the banana.</li><li>Fry the pancakes.</li></ol>
	<p><em>Recipe created by Alice</em></p>
	<p><em>Photography by Bob</em></p>
	</body></html>`)

	if got := p6s3Field(t, veganSocietyScraper, "author", ctx); got != "Recipe created by Alice; Photography by Bob" {
		t.Fatalf("author = %v", got)
	}
	wantIngredients := []string{"1 banana", "1 tbsp oil"}
	if got := p6s3Field(t, veganSocietyScraper, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v", got)
	}
	wantInstructions := "Mash the banana.\nFry the pancakes."
	if got := p6s3Field(t, veganSocietyScraper, "instructions", ctx); got != wantInstructions {
		t.Fatalf("instructions = %q", got)
	}
}

func TestVeganSocietyAuthorFallsBackToSiteName(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@graph":[
		{"@type":"WebSite","name":"The Vegan Society"},
		{"@type":"Recipe","name":"Pancakes"}
	]}
	</script></head><body>
	<h3>Method</h3><ol><li>Cook.</li></ol>
	</body></html>`)

	if got := p6s3Field(t, veganSocietyScraper, "author", ctx); got != "The Vegan Society" {
		t.Fatalf("author = %v", got)
	}
}

func TestVeganSocietySchemaFields(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe",
	 "name":"Banana pancakes","recipeCategory":"Breakfast",
	 "description":"Tasty","image":"https://example.test/pancakes.jpg"}
	</script></head><body></body></html>`)

	checks := map[string]string{
		"title":       "Banana pancakes",
		"category":    "Breakfast",
		"description": "Tasty",
		"image":       "https://example.test/pancakes.jpg",
	}
	for field, want := range checks {
		if got := p6s3Field(t, veganSocietyScraper, field, ctx); got != want {
			t.Fatalf("%s = %v, want %q", field, got, want)
		}
	}
}

func TestVeganSocietyMissingIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body><h2>Ingredients</h2><p>No list.</p></body></html>`)
	_, handled, err := veganSocietyScraper.Fields["ingredients"](ctx)
	if !handled {
		t.Fatal("ingredients was not handled")
	}
	if err == nil || !strings.Contains(err.Error(), "ingredients") {
		t.Fatalf("ingredients err = %v", err)
	}
}
