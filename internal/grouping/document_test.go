package grouping

import (
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
)

func TestDefaultDocument(t *testing.T) {
	html := []byte(`<html><body><div class="wprm-recipe-ingredients"><div class="wprm-recipe-ingredient-group"><h4>Dough</h4><ul><li class="wprm-recipe-ingredient">1 cup flour</li><li class="wprm-recipe-ingredient">2 eggs</li></ul></div></div></body></html>`)
	doc, err := dom.Parse(html)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := DefaultDocument([]string{"1 cup flour", "2 eggs"}, doc)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 1 || groups[0].Purpose != "Dough" || len(groups[0].Ingredients) != 2 {
		t.Fatalf("groups = %#v", groups)
	}
}
