package sites

import (
	"reflect"
	"testing"
)

func TestKwestiaSmakuFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="field-name-field-ilosc-porcji">2 - 4 porcje</div>
	<div class="view-zdjecia"><ul><li class="first"><img src="dish.jpg"></li></ul></div>
	<div class="field-name-field-skladniki">
		<ul><li> 1 kalafior </li><li>4 łyżki oliwy</li></ul>
	</div>
	<div class="field-name-field-przygotowanie">
		<ul><li> Cut   the cauliflower. </li><li>Roast it.</li></ul>
	</div>
	</body></html>`)

	value, handled, err := kwestiaSmakuScraper.Fields["yields"](ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "2 servings" {
		t.Fatalf("yields = %#v", value)
	}

	value, _, err = kwestiaSmakuScraper.Fields["image"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "dish.jpg" {
		t.Fatalf("image = %#v", value)
	}

	value, _, err = kwestiaSmakuScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantIngredients := []string{"1 kalafior", "4 łyżki oliwy"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	value, _, err = kwestiaSmakuScraper.Fields["instructions"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Cut the cauliflower.\nRoast it." {
		t.Fatalf("instructions = %#v", value)
	}
}

func TestKwestiaSmakuMissingFields(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)

	value, handled, err := kwestiaSmakuScraper.Fields["yields"](ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("yields = %#v, want nil", value)
	}

	value, handled, err = kwestiaSmakuScraper.Fields["total_time"](ctx)
	if err != nil || !handled {
		t.Fatalf("total_time: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("total_time = %#v, want nil", value)
	}
}
