package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestGreatBritishChefsDropsMatchingTitlePurpose(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Picadillo",
	 "recipeIngredient":["beef","onion"],"recipeInstructions":[]}
	</script></head><body>
	<div id="recipe-ingredients-start">
		<div id="part-1"><h4>Picadillo</h4><ul><li>beef</li><li>onion</li></ul></div>
	</div>
	</body></html>`)
	value, handled, err := greatBritishChefsIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"beef", "onion"}}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}

func TestGreatBritishChefsYieldsReadsIconParent(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div><span class="gbcicon gbcicon-serves"></span><span> 4 </span></div>
	</body></html>`)
	value, handled, err := greatBritishChefsYields(ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "4 servings" {
		t.Fatalf("yields = %#v, want %q", value, "4 servings")
	}
}
