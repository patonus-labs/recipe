package sites

import (
	"reflect"
	"testing"
)

func TestKeukenLiefdeNLIngredientsOldLayout(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<p><strong>Ingrediënten</strong></p>
	<ul><li>1  kilo  aardappels</li><li>2 uien</li></ul>
	</body></html>`)
	value, handled, err := keukenLiefdeNLScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	want := []string{"1 kilo aardappels", "2 uien"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}
}

func TestKeukenLiefdeNLIngredientsClipboardWins(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<p><strong>Ingrediënten</strong></p>
	<ul><li>ignored</li></ul>
	<div id="clipboard-ingredients"><ul><li>1 cup flour</li></ul></div>
	</body></html>`)
	value, _, err := keukenLiefdeNLScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(value, []string{"1 cup flour"}) {
		t.Fatalf("ingredients = %#v", value)
	}
}

func TestKeukenLiefdeNLInstructionsOldLayout(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<p><strong>Bereiding</strong><br/>
	Step one</p>
	<p>Step two</p>
	<p><img src="https://example.test/photo.jpg"></p>
	<p>Thema recepten, Ovenrecepten</p>
	</body></html>`)
	value, handled, err := keukenLiefdeNLScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "Bereiding Step one\nStep two\nThema recepten, Ovenrecepten"
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}

func TestKeukenLiefdeNLInstructionsPreparationOrder(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="preparation">
		<li>List item</li>
		<p>Paragraph</p>
	</div>
	</body></html>`)
	value, handled, err := keukenLiefdeNLScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "Paragraph\nList item" {
		t.Fatalf("instructions = %q", value)
	}
}
