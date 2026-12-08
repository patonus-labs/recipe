package sites

import (
	"reflect"
	"testing"
)

func felixKitchenStepHTML() string {
	return `<html><body>
	<div class="wp-block-columns is-layout-flex">
		<div class="wp-block-column">
			<p><em>• 1 cup flour<br/>• 2 eggs</em></p>
		</div>
		<div class="wp-block-column">
			<p><mark>1</mark><strong>STEP</strong>:<br/>Line two</p>
			<p>Step three</p>
		</div>
	</div>
	</body></html>`
}

func TestFelixKitchenIngredients(t *testing.T) {
	ctx := testContext(t, felixKitchenStepHTML())
	value, handled, err := felixKitchenScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"1 cup flour", "2 eggs"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestFelixKitchenInstructions(t *testing.T) {
	ctx := testContext(t, felixKitchenStepHTML())
	value, handled, err := felixKitchenScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "1 STEP:\nLine two\nStep three"
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}

func TestFelixKitchenDescriptionStopsAtNonParagraph(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="entry-content">
		<p>One <br/>Two</p>
		<p>Three</p>
		<figure><p>Ignored</p></figure>
		<p>Also ignored</p>
	</div></body></html>`)
	value, handled, err := felixKitchenScraper.Fields["description"](ctx)
	if err != nil || !handled {
		t.Fatalf("description: handled=%v err=%v", handled, err)
	}
	if value != "One Two\nThree" {
		t.Fatalf("description = %q", value)
	}
}

func TestFelixKitchenYieldsAndAuthor(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<span class="author"><a href="/author">FEL!X</a></span>
	<p class="ti">PICCATA</p>
	<p><strong>2 Portionen als Hauptgericht</strong></p>
	</body></html>`)
	author, handled, err := felixKitchenScraper.Fields["author"](ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if author != "FEL!X" {
		t.Fatalf("author = %q", author)
	}
	yields, handled, err := felixKitchenScraper.Fields["yields"](ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if yields != "2 Portionen als Hauptgericht" {
		t.Fatalf("yields = %q", yields)
	}
}
