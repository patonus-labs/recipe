package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestGordonRamsayFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<aside class="recipe-ingredients">
	  <p class="recipe-division"><span>Mojo Sauce:</span></p>
	  <ul class="recipe-division">
	    <li><span>2 cloves garlic</span></li>
	    <li><span>Kosher salt&nbsp;</span></li>
	  </ul>
	</aside>
	<article class="recipe-instructions">
	  <ol class="recipe-division">
	    <li>Blend the sauce until smooth.</li>
	    <li>Roast the chicken for 20 minutes.</li>
	  </ol>
	</article>
	<ul class="categories clearfix">
	  <li><a class="active" href="/gr/recipes/category/chicken"><span>Chicken</span> (13)</a></li>
	</ul>
	</body></html>`)

	value, handled, err := gordonRamsayScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "Chicken" {
		t.Fatalf("category = %#v", value)
	}

	value, handled, err = gordonRamsayScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, []string{"2 cloves garlic", "Kosher salt"}) {
		t.Fatalf("ingredients = %#v", value)
	}

	value, handled, err = gordonRamsayScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := []schema.Instruction{
		{Text: "Blend the sauce until smooth.", Kind: "step"},
		{Text: "Roast the chicken for 20 minutes.", Kind: "step"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
}

func TestGordonRamsayMissingMarkupFallsBack(t *testing.T) {
	ctx := testContext(t, `<html><body><p>No recipe markup.</p></body></html>`)
	for _, field := range []string{"category", "ingredients", "instructions"} {
		value, handled, err := gordonRamsayScraper.Fields[field](ctx)
		if err != nil || handled || value != nil {
			t.Fatalf("%s: value=%#v handled=%v err=%v", field, value, handled, err)
		}
	}
}
