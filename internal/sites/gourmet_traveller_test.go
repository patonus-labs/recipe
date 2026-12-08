package sites

import (
	"reflect"
	"testing"
)

func TestShard5GourmetTravellerCategoryAndIngredients(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"x",
	 "recipeIngredient":["1 tbsp oil","Yoghurt Dressing"],
	 "recipeInstructions":[]}
	</script></head><body>
		<span class="related-tags__label">Cuisine:</span><span>Greek</span>
		<span class="related-tags__label">Recipe Course:</span><span> Main </span>
		<div class="recipe-ingredients__title">Yoghurt Dressing</div>
	</body></html>`)

	value, handled, err := gourmetTravellerScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "Main" {
		t.Fatalf("category = %#v, want %q", value, "Main")
	}

	ingredients := gourmetTravellerIngredients(ctx)
	want := []string{"1 tbsp oil"}
	if !reflect.DeepEqual(ingredients, want) {
		t.Fatalf("ingredients = %#v, want %#v", ingredients, want)
	}
}

func TestShard5GourmetTravellerCategoryMissing(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	value, handled, err := gourmetTravellerScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "" {
		t.Fatalf("category = %#v, want empty", value)
	}
}
