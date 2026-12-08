package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestTheGlutenFreeAustrianDropsSchemaTitlePurpose(t *testing.T) {
	ctx := shard4Context(t, `<!doctype html><html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Cinnamon Sugar","recipeIngredient":["1 sugar","1 cinnamon"]}
</script></head><body>
<div class="mv-create-ingredients"><h4>Cinnamon Sugar</h4><ul><li>1 sugar</li></ul></div>
<div class="mv-create-ingredients"><h4>Topping</h4><ul><li>1 cinnamon</li></ul></div>
</body></html>`)

	groups := shard4Field(t, theGlutenFreeAustrianScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"1 sugar"}},
		{Ingredients: []string{"1 cinnamon"}, Purpose: "Topping"},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}
