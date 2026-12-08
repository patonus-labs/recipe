package sites

import (
	"reflect"
	"testing"
)

func aberleHomeFieldValue(t *testing.T, scraper *Scraper, field string, ctx *Context) any {
	t.Helper()
	fn := scraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil || !handled {
		t.Fatalf("%s: handled=%v err=%v", field, handled, err)
	}
	return value
}

func TestAberleHomeFallbacks(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta name="author" content="Leanna Aberle">
	</head><body>
	<h1 class="entry-title">Sourdough Einkorn Donut Muffins</h1>
	<div class="mv-create-category">Category: Sourdough Recipes</div>
	<div class="mv-create-time-total"><span class="mv-create-time-format"><span class="mv-time-part">27 minutes</span></span></div>
	<div class="mv-create-time-active"><span class="mv-create-time-format"><span class="mv-time-part">17 minutes</span></span></div>
	<div class="mv-create-time-prep"><span class="mv-create-time-format"><span class="mv-time-part">10 minutes</span></span></div>
	<div class="mv-create-time-yield"><span class="mv-create-time-format">12 standard muffins</span></div>
	<div class="mv-create-ingredients"><ul><li> 240g whole wheat flour </li><li>2 large eggs</li></ul></div>
	<div class="mv-create-description"><p> Cinnamon-sugar muffins. </p></div>
	<div class="mv-create-instructions"><ol><li> Mix. </li><li> Bake. </li></ol></div>
	<div class="mv-create-reviews" data-mv-create-rating="4.9" data-mv-create-total-ratings="8"></div>
	<div class="mv-create-nutrition-calories"><span class="mv-create-nutrition-label">Calories:</span> 242</div>
	<div class="mv-create-nutrition-carbohydrates"><span class="mv-create-nutrition-label">Carbohydrates:</span> 38g</div>
	<div class="mv-create-nutrition-trans-fat"><span class="mv-create-nutrition-label">Trans Fat:</span> 0g</div>
	</body></html>`)

	if got := aberleHomeFieldValue(t, aberleHomeScraper, "title", ctx); got != "Sourdough Einkorn Donut Muffins" {
		t.Fatalf("title = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "author", ctx); got != "Leanna Aberle" {
		t.Fatalf("author = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "category", ctx); got != "Sourdough Recipes" {
		t.Fatalf("category = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "prep_time", ctx); got != 10 {
		t.Fatalf("prep_time = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "cook_time", ctx); got != 17 {
		t.Fatalf("cook_time = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "total_time", ctx); got != 27 {
		t.Fatalf("total_time = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "yields", ctx); got != "12 standard muffins" {
		t.Fatalf("yields = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "ingredients", ctx); !reflect.DeepEqual(got, []string{"240g whole wheat flour", "2 large eggs"}) {
		t.Fatalf("ingredients = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "instructions", ctx); got != "Mix.\nBake." {
		t.Fatalf("instructions = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "ratings", ctx); got != 4.9 {
		t.Fatalf("ratings = %v", got)
	}
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "ratings_count", ctx); got != 8 {
		t.Fatalf("ratings_count = %v", got)
	}
	nutrients := aberleHomeFieldValue(t, aberleHomeScraper, "nutrients", ctx)
	wantNutrients := map[string]string{
		"calories":            "242",
		"carbohydrateContent": "38g",
		"transFatContent":     "0g",
	}
	if !reflect.DeepEqual(nutrients, wantNutrients) {
		t.Fatalf("nutrients = %v, want %v", nutrients, wantNutrients)
	}
}

func TestAberleHomeTimeParsesHours(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="mv-create-time-total"><span class="mv-create-time-format"><span class="mv-time-part">22 hours</span></span></div>
	</body></html>`)
	if got := aberleHomeFieldValue(t, aberleHomeScraper, "total_time", ctx); got != 1320 {
		t.Fatalf("total_time = %v", got)
	}
}
