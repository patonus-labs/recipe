package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/opengraph"
	"github.com/patonus-labs/recipe/internal/schema"
)

func mixed1NewContext(t *testing.T, html string) *Context {
	t.Helper()
	htmlBytes := []byte(html)
	doc, err := dom.Parse(htmlBytes)
	if err != nil {
		t.Fatalf("parse dom: %v", err)
	}
	schemaData, err := schema.Parse(htmlBytes)
	if err != nil {
		t.Fatalf("parse schema: %v", err)
	}
	og, err := opengraph.Parse(htmlBytes, "https://example.com/recipe")
	if err != nil {
		t.Fatalf("parse opengraph: %v", err)
	}
	return &Context{HTML: htmlBytes, URL: "https://example.com/recipe", DOM: doc, Schema: schemaData, OpenGraph: og}
}

func TestAFarmGirlsDabblesIngredients(t *testing.T) {
	ctx := mixed1NewContext(t, `<ul>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-amount">1</span>
			<span class="wprm-recipe-ingredient-unit">cup</span>
			<span class="wprm-recipe-ingredient-name">flour</span>
			<span class="wprm-recipe-ingredient-notes">sifted</span>
		</li>
		<li class="wprm-recipe-ingredient">
			<span class="wprm-recipe-ingredient-amount">2</span>
			<span class="wprm-recipe-ingredient-name">eggs</span>
		</li>
	</ul>`)
	got := aFarmGirlsDabblesIngredients(ctx)
	want := []string{"1 cup flour sifted", "2 eggs"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
