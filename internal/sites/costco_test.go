package sites

import (
	"reflect"
	"testing"
)

func TestCostcoColumnFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="col-xs-12 col-md-5 extra"><ul><li>wrong column</li></ul></div>
	<div class="col-xs-12 col-md-5">
		<h1 style="font-size: 2.5em;"><strong> Chicken   Salad </strong></h1>
		<ul><li> 1 cup  grapes </li><li>2 cups chicken</li></ul>
		<p>Step one</p>
		<p></p>
		<p>Step two</p>
	</div>
	<div class="col-xs-12 col-sm-12 col-md-6 extra"></div>
	<div class="col-xs-12 col-md-6"><img src="main.jpg"></div>
	</body></html>`)

	value, handled, err := costcoScraper.Fields["title"](ctx)
	if err != nil || !handled {
		t.Fatalf("title: handled=%v err=%v", handled, err)
	}
	if value != "Chicken Salad" {
		t.Fatalf("title = %#v", value)
	}

	value, _, err = costcoScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantIngredients := []string{"1 cup grapes", "2 cups chicken"}
	if !reflect.DeepEqual(value, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", value, wantIngredients)
	}

	value, _, err = costcoScraper.Fields["instructions"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Step one\nStep two" {
		t.Fatalf("instructions = %#v", value)
	}

	value, _, err = costcoScraper.Fields["image"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "main.jpg" {
		t.Fatalf("image = %#v", value)
	}
}

func TestCostcoImageRequiresSrc(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="col-xs-12 col-md-6"><img alt="missing source"></div>
	</body></html>`)

	value, handled, err := costcoScraper.Fields["image"](ctx)
	if err != nil || !handled {
		t.Fatalf("image: handled=%v err=%v", handled, err)
	}
	if value != nil {
		t.Fatalf("image = %#v, want nil", value)
	}
}
