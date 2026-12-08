package sites

import (
	"reflect"
	"testing"
)

func TestThirtySecondsArticleFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
<script type="application/ld+json">{not json</script>
<script type="application/ld+json">
{
  "@context": "https://schema.org",
  "@type": "Article",
  "name": "  Chipotle   Chicken  ",
  "headline": "Other headline",
  "author": [{"@type": "Person", "name": "30Seconds Food"}],
  "image": [{"url": "https://example.com/chicken.jpg"}]
}
</script>
</head><body></body></html>`)

	if got := thirtySecondsTestField(t, ctx, "author"); got != "30Seconds Food" {
		t.Fatalf("author = %#v", got)
	}
	if got := thirtySecondsTestField(t, ctx, "title"); got != "Chipotle Chicken" {
		t.Fatalf("title = %#v", got)
	}
	if got := thirtySecondsTestField(t, ctx, "image"); got != "https://example.com/chicken.jpg" {
		t.Fatalf("image = %#v", got)
	}
}

func TestThirtySecondsMarkupIngredientsAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body><p>
	<strong>Prep Time: 5 minutes<br>
	Total Time: 20 minutes
	<br>
	Servings: 4
	</strong></p><p>
	<strong>Ingredients</strong></p><ul>
	<li>1 pound chicken tenders, cut into bite-sized pieces</li>
	<li>1/4 cup&nbsp;<a href="#">flour</a></li>
	</ul><p>
	<strong>Here's how to make it:</strong></p><ol>
	<li>Mix.</li>
	<li>Bake.</li>
	</ol></body></html>`)

	wantIngredients := []string{"1 pound chicken tenders, cut into bite-sized pieces", "1/4 cup flour"}
	if got := thirtySecondsTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}
	if got := thirtySecondsTestField(t, ctx, "instructions"); got != "Mix.\nBake." {
		t.Fatalf("instructions = %#v", got)
	}
	if got := thirtySecondsTestField(t, ctx, "total_time"); got != 20 {
		t.Fatalf("total_time = %#v", got)
	}
	if got := thirtySecondsTestField(t, ctx, "yields"); got != "4 servings" {
		t.Fatalf("yields = %#v", got)
	}
}

func TestThirtySecondsIngredientsWithoutHeader(t *testing.T) {
	ctx := testContext(t, `<html><body><p>
	<strong>Servings: 2</strong></p><ul>
	<li>1 cup flour</li>
	<li>2 eggs</li>
	</ul><p>Directions</p><ol><li>Mix.</li></ol></body></html>`)

	want := []string{"1 cup flour", "2 eggs"}
	if got := thirtySecondsTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
	if got := thirtySecondsTestField(t, ctx, "instructions"); got != "Mix." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestThirtySecondsMissingDirectionsAndServings(t *testing.T) {
	ctx := testContext(t, `<html><body><strong>Ingredients</strong><ul><li>1 cup flour</li></ul></body></html>`)
	if got := thirtySecondsTestField(t, ctx, "instructions"); got != "" {
		t.Fatalf("instructions = %#v, want empty", got)
	}
	value, handled, err := thirtySecondsScraper.Fields["yields"](ctx)
	if err != nil || !handled {
		t.Fatalf("yields handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("yields = %#v, want nil", value)
	}
}

func thirtySecondsTestField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	fn := thirtySecondsScraper.Fields[field]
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
