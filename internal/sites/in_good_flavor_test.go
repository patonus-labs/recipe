package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestInGoodFlavorAuthorCombinesSignature(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Wings",
	 "author":{"@type":"Person","name":"Schema Author"},"recipeIngredient":[],"recipeInstructions":[]}
	</script></head><body><div class="text-signature">Thao</div></body></html>`)
	value, handled, err := inGoodFlavorAuthor(ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Thao | Schema Author" {
		t.Fatalf("author = %#v", value)
	}
}

func TestInGoodFlavorCollapsesSingleGroup(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Wings",
	 "recipeIngredient":["1 cup flour","2 eggs"],"recipeInstructions":[]}
	</script></head><body>
	<div class="dr-ingredients-list"><h4>For the wings</h4>
		<ul><li class="dr-ingredient-name">1 cup flour</li><li class="dr-ingredient-name">2 eggs</li></ul>
	</div>
	</body></html>`)
	value, handled, err := inGoodFlavorIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"1 cup flour", "2 eggs"}}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
