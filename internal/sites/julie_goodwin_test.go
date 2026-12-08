package sites

import (
	"reflect"
	"testing"
)

func julieGoodwinField(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := julieGoodwinScraper.Fields[field]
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

func TestJulieGoodwinTimesAndYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
<h2><strong><i class="icon-normal fa fa-cutlery"></i> Serves&nbsp;6</strong></h2>
<h4><strong>Prep time&nbsp;=</strong>&nbsp;10 mins</h4>
<h3><strong>cooking time&nbsp;|</strong>&nbsp;35 minutes</h3>
</body></html>`)
	if got := julieGoodwinField(t, "prep_time", ctx); got != 10 {
		t.Fatalf("prep_time = %#v", got)
	}
	if got := julieGoodwinField(t, "cook_time", ctx); got != 35 {
		t.Fatalf("cook_time = %#v", got)
	}
	if got := julieGoodwinField(t, "total_time", ctx); got != 45 {
		t.Fatalf("total_time = %#v", got)
	}
	if got := julieGoodwinField(t, "yields", ctx); got != "Serves 6" {
		t.Fatalf("yields = %#v", got)
	}

	fallback := testContext(t, `<html><body><h4>Makes 12 pieces</h4></body></html>`)
	if got := julieGoodwinField(t, "yields", fallback); got != "Makes 12 pieces" {
		t.Fatalf("fallback yields = %#v", got)
	}
	if got := julieGoodwinField(t, "prep_time", fallback); got != 0 {
		t.Fatalf("missing prep_time = %#v", got)
	}
}

func TestJulieGoodwinIngredients(t *testing.T) {
	list := testContext(t, `<html><body><ul class="ingredients">
<li> 2 zucchini, grated </li><li>5 eggs</li></ul></body></html>`)
	want := []string{"2 zucchini, grated", "5 eggs"}
	if got := julieGoodwinField(t, "ingredients", list); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v", got)
	}

	heading := testContext(t, `<html><body><h4>Ingredients</h4>
<h5>• 1 cup flour
• 2 eggs</h5></body></html>`)
	want = []string{"1 cup flour", "2 eggs"}
	if got := julieGoodwinField(t, "ingredients", heading); !reflect.DeepEqual(got, want) {
		t.Fatalf("bullet ingredients = %#v", got)
	}
}

func TestJulieGoodwinInstructions(t *testing.T) {
	steps := testContext(t, `<html><body>
<p><strong>STEP 1 </strong>| Preheat the oven.</p>
<p><strong>STEP 2 </strong>| Bake until golden.</p>
</body></html>`)
	if got := julieGoodwinField(t, "instructions", steps); got != "Preheat the oven.\nBake until golden." {
		t.Fatalf("STEP instructions = %#v", got)
	}

	method := testContext(t, `<html><body><h4>Method</h4>
<p><strong>1.</strong> Mix the batter.</p>
<p><strong>2.</strong> Bake for 20 minutes.</p>
</body></html>`)
	if got := julieGoodwinField(t, "instructions", method); got != "Mix the batter.\nBake for 20 minutes." {
		t.Fatalf("Method instructions = %#v", got)
	}
}

func TestJulieGoodwinImageSearchesAfterContainer(t *testing.T) {
	ctx := testContext(t, `<html><body>
<img src="logo.jpg">
<div class="inner-wrap"><form></form></div>
<span><img src="recipe.jpg"></span>
</body></html>`)
	if got := julieGoodwinField(t, "image", ctx); got != "recipe.jpg" {
		t.Fatalf("image = %#v", got)
	}
}
