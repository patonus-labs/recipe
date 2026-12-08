package sites

import (
	"reflect"
	"testing"
)

func TestBricelEtBaklavaPositionalSections(t *testing.T) {
	ctx := testContext(t, `<html><body>
<a class="Post-tag">Boulangerie</a>
<a class="Post-tag">Recettes de pains</a>
<h1 class="Post-title"> Bürli de Saint-Gall </h1>
<a class="ob-link-img" href="https://example.com/pain.jpg"></a>
<div class="Post-body">
	<div class="ob-section ob-section-html">
		<p>Description text</p>
		<b>not an ingredient</b>
	</div>
	<div class="ob-section ob-section-html">
		<p>Recette pour 2</p>
		<b>1 cup flour</b>
		<b>2 eggs</b>
	</div>
	<ul><li>Step one</li></ul>
	<ul><li>Step two</li></ul>
</div>
</body></html>`)

	if got := bricelEtBaklavaTestField(t, ctx, "category"); got != "Boulangerie\nRecettes de pains" {
		t.Fatalf("category = %q", got)
	}
	if got := bricelEtBaklavaTestField(t, ctx, "description"); got != "Description text not an ingredient" {
		t.Fatalf("description = %q", got)
	}
	if got := bricelEtBaklavaTestField(t, ctx, "image"); got != "https://example.com/pain.jpg" {
		t.Fatalf("image = %q", got)
	}
	if got := bricelEtBaklavaTestField(t, ctx, "title"); got != "Bürli de Saint-Gall" {
		t.Fatalf("title = %q", got)
	}
	if got := bricelEtBaklavaTestField(t, ctx, "instructions"); got != "Step one\nStep two" {
		t.Fatalf("instructions = %q", got)
	}
	wantIngredients := []string{"1 cup flour", "2 eggs"}
	if got := bricelEtBaklavaTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}
	if got := bricelEtBaklavaTestField(t, ctx, "yields"); got != "Recette pour 2" {
		t.Fatalf("yields = %q", got)
	}
}

func TestBricelEtBaklavaMissingSecondSection(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="Post-body">
	<div class="ob-section ob-section-html"><p>Only intro</p></div>
</div></body></html>`)
	wantIngredients := []string{}
	if got := bricelEtBaklavaTestField(t, ctx, "ingredients"); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}
	if got := bricelEtBaklavaTestField(t, ctx, "yields"); got != "" {
		t.Fatalf("yields = %q", got)
	}
}

func bricelEtBaklavaTestField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	fn := bricelEtBaklavaScraper.Fields[field]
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
