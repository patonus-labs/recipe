package sites

import (
	"reflect"
	"testing"
)

func TestHairyBikersCategory(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div itemscope itemtype="http://schema.org/Recipe">
	  <a href="https://www.hairybikers.com/recipes?dish-type=curry#recipes" itemprop="recipeCategory">Curry</a>
	  <a href="https://www.hairybikers.com/recipes?dish-type=main#recipes" itemprop="recipeCategory">Main</a>
	</div>
	</body></html>`)
	value, handled, err := hairyBikersScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	want := []string{"Curry", "Main"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("category = %#v, want %#v", value, want)
	}
}
