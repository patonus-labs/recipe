package sites

import (
	"reflect"
	"testing"
)

func TestBodybuildingCategory(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="bb-recipe__desktop-tags">
		<div class="bb-recipe__topic">Side Dishes</div>
		<div class="bb-recipe__topic">Vegetarian</div>
		<div class="bb-recipe__topic">High-Protein</div>
	</div>
	</body></html>`)
	value, handled, err := bodybuildingScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	if value != "Side Dishes,Vegetarian,High-Protein" {
		t.Fatalf("category = %q", value)
	}
}

func TestBodybuildingInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body><ol class="bb-recipe__directions-list">
	<li>  First   step </li>
	<li>Second
	step</li>
	</ol></body></html>`)
	value, handled, err := bodybuildingScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "1. First step\n2. Second step"
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}

func TestBodybuildingIngredientsAndImage(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="bb-recipe-header-image"><img data-src="ignored" src="https://example.test/a.jpg"></div>
	<ul class="bb-recipe__ingredient-list"><li> 1  tbsp   oil </li><li>2 eggs</li></ul>
	</body></html>`)
	value, handled, err := bodybuildingScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"1 tbsp oil", "2 eggs"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
	image, handled, err := bodybuildingScraper.Fields["image"](ctx)
	if err != nil || !handled {
		t.Fatalf("image: handled=%v err=%v", handled, err)
	}
	if image != "https://example.test/a.jpg" {
		t.Fatalf("image = %q", image)
	}
}
