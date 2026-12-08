package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func meljoulwanFieldValue(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := meljoulwanScraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil || !handled {
		t.Fatalf("%s: handled=%v err=%v", field, handled, err)
	}
	return value
}

func TestMeljoulwanCustomParsing(t *testing.T) {
	ctx := testContext(t, `<html><head><title> Pesto Chicken Meatballs </title></head><body>
	<div class="post-author">Posted by <span>Melissa Joulwan</span><span class="orange">March 17, 2014</span></div>
	<div class="post-info"><div class="post-category">IN
		<a class="lnk" href="/blog">Blog</a><a class="lnk" href="/poultry">Poultry</a><a class="lnk" href="/recipes">Recipes</a>
	</div></div>
	<div class="recipe-copy"><h2>Chicken Pesto Meatballs</h2><p><em>Serves 2-4 | Prep 10 min | Cook 25 min | Whole30</em></p></div>
	<div class="tabbed-list">
		<h6>Meatballs:</h6>
		<ul><li><p>1/2 cup (packed) fresh basil leaves</p></li><li><p>1 &nbsp;(8 ounce) can tomato sauce</p></li></ul>
		<h6>Sauce:</h6>
		<ul><li><p>1 teaspoon olive oil</p></li></ul>
	</div>
	<div class="numbered-list">
		<div class="num-list-group"><div class="num-list-num">1</div><div class="num-list-copy"><p> First step. </p></div></div>
		<div class="num-list-group"><div class="num-list-num">2</div><div class="num-list-copy"><p>Second step.</p></div></div>
	</div>
	</body></html>`)

	if got := meljoulwanFieldValue(t, "author", ctx); got != "Melissa Joulwan" {
		t.Fatalf("author = %v", got)
	}
	if got := meljoulwanFieldValue(t, "title", ctx); got != "Pesto Chicken Meatballs" {
		t.Fatalf("title = %v", got)
	}
	if got := meljoulwanFieldValue(t, "category", ctx); got != "Poultry,Recipes" {
		t.Fatalf("category = %v", got)
	}
	if got := meljoulwanFieldValue(t, "prep_time", ctx); got != 10 {
		t.Fatalf("prep_time = %v", got)
	}
	if got := meljoulwanFieldValue(t, "cook_time", ctx); got != 25 {
		t.Fatalf("cook_time = %v", got)
	}
	if got := meljoulwanFieldValue(t, "total_time", ctx); got != nil {
		t.Fatalf("total_time without total text = %v, want nil", got)
	}
	if got := meljoulwanFieldValue(t, "yields", ctx); got != "2 servings" {
		t.Fatalf("yields = %v", got)
	}
	if got := meljoulwanFieldValue(t, "language", ctx); got != "en-US" {
		t.Fatalf("language = %v", got)
	}
	wantIngredients := []string{
		"1/2 cup (packed) fresh basil leaves",
		"1 \u00a0(8 ounce) can tomato sauce",
		"1 teaspoon olive oil",
	}
	if got := meljoulwanFieldValue(t, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %q", got)
	}
	if got := meljoulwanFieldValue(t, "instructions", ctx); got != "First step.\nSecond step." {
		t.Fatalf("instructions = %v", got)
	}

	ctx.Ingredients = wantIngredients
	value := meljoulwanFieldValue(t, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{
		{Ingredients: wantIngredients[:2], Purpose: "Meatballs:"},
		{Ingredients: wantIngredients[2:], Purpose: "Sauce:"},
	}
	if !reflect.DeepEqual(value, wantGroups) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, wantGroups)
	}
}

func TestMeljoulwanTotalTimePattern(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-copy"><p>Serves 2 | Total time: 15 minutes | Whole30</p></div>
	</body></html>`)
	if got := meljoulwanFieldValue(t, "total_time", ctx); got != 15 {
		t.Fatalf("total_time = %v", got)
	}
}

func TestMeljoulwanMissingTimingPatternsReturnEmpty(t *testing.T) {
	ctx := testContext(t, `<html><head><title>No timing</title></head><body>
	<div class="post-author"><span>Melissa Joulwan</span></div>
	<div class="recipe-copy"><p>No recipe metadata here.</p></div>
	</body></html>`)

	for _, field := range []string{"prep_time", "cook_time", "total_time", "yields"} {
		if got := meljoulwanFieldValue(t, field, ctx); got != nil {
			t.Fatalf("%s = %v, want nil", field, got)
		}
	}
}
