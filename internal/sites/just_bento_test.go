package sites

import (
	"reflect"
	"testing"
)

func TestJustBentoInstructionsStopsAtNextSection(t *testing.T) {
	ctx := testContext(t, `<html><head>
<meta property="og:title" content="Recipe: Orange Juice Carrots">
</head><body>
<div class="field-name-body">
  <h3>Recipe: Orange Juice Carrots</h3>
  <ul><li>The thick end of 3 large carrots</li><li>1/4 tsp. salt</li></ul>
  <div>Not a paragraph; skipped before steps begin.</div>
  <p>First step.</p>
  <p>Second step.</p>
  <h3>Variation</h3>
  <p>Not a step.</p>
</div>
</body></html>`)

	if got := justBentoTestField(t, ctx, "title"); got != "Orange Juice Carrots" {
		t.Fatalf("title = %#v", got)
	}
	wantIngredients := []string{"The thick end of 3 large carrots", "1/4 tsp. salt"}
	if got := justBentoTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}
	if got := justBentoTestField(t, ctx, "instructions"); got != "First step.\nSecond step." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestJustBentoConstantAndMetadataFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
<meta property="og:title" content="Recipe: Carrots">
</head><body>
<div class="field-name-body">
  <p><img src="http://example.com/carrots.jpg" class="centerimg" /></p>
</div>
<div class="field-name-taxonomy-vocabulary-2">
  <a href="/time" typeof="skos:Concept">Time required: 10-20 minutes</a>
</div>
</body></html>`)

	if got := justBentoTestField(t, ctx, "site_name"); got != "Just Bento" {
		t.Fatalf("site_name = %#v", got)
	}
	if got := justBentoTestField(t, ctx, "yields"); got != "1" {
		t.Fatalf("yields = %#v", got)
	}
	if got := justBentoTestField(t, ctx, "image"); got != "http://example.com/carrots.jpg" {
		t.Fatalf("image = %#v", got)
	}
	if got := justBentoTestField(t, ctx, "total_time"); got != 20 {
		t.Fatalf("total_time = %#v", got)
	}
}

func TestJustBentoInstructionsWithoutSteps(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="field-name-body">
<h3>Recipe: Nothing</h3>
<ul><li>1 cup flour</li></ul>
<h3>Variation</h3>
</div></body></html>`)
	value, handled, err := justBentoScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("instructions = %#v, want nil", value)
	}
}

func justBentoTestField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	fn := justBentoScraper.Fields[field]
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
