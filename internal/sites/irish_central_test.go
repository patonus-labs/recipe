package sites

import (
	"reflect"
	"testing"
)

func irishCentralField(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := irishCentralScraper.Fields[field]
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

func TestIrishCentralIngredientsParagraphs(t *testing.T) {
	ctx := testContext(t, `<html><body>
<p><strong>Ingredients:</strong></p>
<p>- 1 cup flour</p>
<p>Most read</p>
<p>- 2 eggs</p>
<p>2 tbsp sugar</p>
<p>Method:</p>
<p>- not an ingredient</p>
</body></html>`)
	want := []string{"1 cup flour", "2 eggs", "2 tbsp sugar"}
	if got := irishCentralField(t, "ingredients", ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v", got)
	}
}

func TestIrishCentralIngredientsFallsBackToUnorderedList(t *testing.T) {
	ctx := testContext(t, `<html><body>
<p>Ingredients:</p>
<p>No quantity here</p>
<ul><li>1 cup flour</li><li>Most read</li><li>2 eggs</li></ul>
</body></html>`)
	want := []string{"1 cup flour", "2 eggs"}
	if got := irishCentralField(t, "ingredients", ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v", got)
	}
}

func TestIrishCentralInstructionsStopAtStar(t *testing.T) {
	ctx := testContext(t, `<html><body>
<p><strong>Method:</strong></p>
<p>Mix <b>well</b>.</p>
<p>* Originally published earlier.</p>
<p>Do not include this.</p>
</body></html>`)
	if got := irishCentralField(t, "instructions", ctx); got != "Mix well." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestIrishCentralMetadataAndYields(t *testing.T) {
	ctx := testContext(t, `<html><head>
<meta property="og:title" content="Apple tart">
<meta property="og:description" content="A tart.">
<meta name="keywords" content=" IrishCentral, Irish news ,Irish entertainment	">
</head><body>
<div class="article-header-byline-author"> Bord Bia </div>
<strong>Serves: 4</strong>
</body></html>`)
	if got := irishCentralField(t, "author", ctx); got != "Bord Bia" {
		t.Fatalf("author = %#v", got)
	}
	if got := irishCentralField(t, "title", ctx); got != "Apple tart" {
		t.Fatalf("title = %#v", got)
	}
	if got := irishCentralField(t, "description", ctx); got != "A tart." {
		t.Fatalf("description = %#v", got)
	}
	if got := irishCentralField(t, "keywords", ctx); !reflect.DeepEqual(got, []string{"IrishCentral", "Irish news", "Irish entertainment"}) {
		t.Fatalf("keywords = %#v", got)
	}
	if got := irishCentralField(t, "yields", ctx); got != "4 servings" {
		t.Fatalf("yields = %#v", got)
	}
	if got := irishCentralField(t, "total_time", ctx); got != nil {
		t.Fatalf("total_time = %#v", got)
	}
}
