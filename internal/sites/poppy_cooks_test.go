package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestPoppyCooksImageSrcsetPicksWidest(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="fl-post-thumb">
  <img src="fallback.jpg" data-srcset="a.jpg 300w, b.jpg 1024w, malformed, c.jpg 450w, d.jpg 2048w">
</div>
</body></html>`)
	if got := poppyCooksTestField(t, ctx, "image"); got != "d.jpg" {
		t.Fatalf("image = %#v, want %q", got, "d.jpg")
	}
}

func TestPoppyCooksImageFallsBackToSrc(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="fl-post-thumb"><img src="https://example.com/photo.jpg"></div>
</body></html>`)
	if got := poppyCooksTestField(t, ctx, "image"); got != "https://example.com/photo.jpg" {
		t.Fatalf("image = %#v", got)
	}
}

func TestPoppyCooksAuthorAndYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div itemscope itemprop="author"><meta itemprop="url" content="/author/jane"><meta itemprop="name" content=" Jane  Doe "></div>
<div class="kw-recipe-servings"><strong>Serves 4</strong></div>
</body></html>`)
	if got := poppyCooksTestField(t, ctx, "author"); got != "Jane Doe" {
		t.Fatalf("author = %#v", got)
	}
	if got := poppyCooksTestField(t, ctx, "yields"); got != "4 servings" {
		t.Fatalf("yields = %#v", got)
	}
}

func TestPoppyCooksIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="ingredients-groups">
  <h4>For the batter</h4>
  <ul class="ingredients-list">
    <li class="metric">2 eggs</li>
    <li class="metric">1 cup flour</li>
  </ul>
  <h4>For the topping</h4>
  <ul class="ingredients-list">
    <li class="metric">1 tbsp sugar</li>
  </ul>
</div>
</body></html>`)
	ctx.Ingredients = []string{"2 eggs", "1 cup flour", "1 tbsp sugar"}

	value, handled, err := poppyCooksScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"2 eggs", "1 cup flour"}, Purpose: "For the batter"},
		{Ingredients: []string{"1 tbsp sugar"}, Purpose: "For the topping"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("groups = %#v, want %#v", value, want)
	}
}

func TestPoppyCooksIngredientsAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
<ul class="ingredients-list">
  <li class="metric">2 eggs</li>
  <li class="imperial hide">ignored</li>
  <li class="metric">1 cup flour</li>
</ul>
<ol class="method"><li>Whisk.</li><li> </li><li>Bake.</li></ol>
</body></html>`)
	wantIngredients := []string{"2 eggs", "1 cup flour"}
	if got := poppyCooksTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}
	if got := poppyCooksTestField(t, ctx, "instructions"); got != "Whisk.\nBake." {
		t.Fatalf("instructions = %#v", got)
	}
}

func poppyCooksTestField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	fn := poppyCooksScraper.Fields[field]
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
