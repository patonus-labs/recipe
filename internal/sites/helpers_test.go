package sites

import (
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/opengraph"
	"github.com/patonus-labs/recipe/internal/schema"
)

func testContext(t *testing.T, html string) *Context {
	t.Helper()
	doc, err := dom.Parse([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	data, err := schema.Parse([]byte(html))
	if err != nil {
		t.Fatal(err)
	}
	og, err := opengraph.ParseDocument(doc, "")
	if err != nil {
		t.Fatal(err)
	}
	return &Context{HTML: []byte(html), DOM: doc, Schema: data, OpenGraph: og}
}

func TestEquipment(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="wprm-recipe-equipment-name">Oven*</div>
<div class="wprm-recipe-equipment-name">Oven</div>
<div class="wprm-recipe-equipment-name"> </div>
</body></html>`)
	value, handled, err := Equipment(ctx)
	if err != nil || !handled {
		t.Fatalf("Equipment: %v %v", handled, err)
	}
	items := value.([]string)
	if len(items) != 1 || items[0] != "Oven" {
		t.Fatalf("Equipment = %v", items)
	}
}

func TestTextHelpers(t *testing.T) {
	ctx := testContext(t, `<html><body><h1 class="title">  A &amp; B </h1><a href="/x">Link</a></body></html>`)
	if got := Text(ctx, "h1.title"); got != "A & B" {
		t.Fatalf("Text = %q", got)
	}
	if got := Attr(ctx, "a", "href"); got != "/x" {
		t.Fatalf("Attr = %q", got)
	}
	if got := Texts(ctx, "h1.title"); len(got) != 1 || got[0] != "A & B" {
		t.Fatalf("Texts = %v", got)
	}
}

func TestGrouped(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"x","recipeIngredient":["1 tbsp oil"],"recipeInstructions":[]}</script></head><body>
<div class="group">Dressing</div><ul><li>1 tbsp oil</li></ul>
</body></html>`)
	value, handled, err := Grouped(ctx, ".group", "li")
	if err != nil || !handled {
		t.Fatalf("Grouped: %v %v", handled, err)
	}
	groups := value.([]grouping.Group)
	if len(groups) != 1 || groups[0].Purpose != "Dressing" {
		t.Fatalf("Grouped = %+v", groups)
	}
}
