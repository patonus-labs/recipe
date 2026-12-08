package sites

import (
	"reflect"
	"testing"
)

func TestRickBaylessTitleStrippedText(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="page-header"><h1>
		Mango Guacamole
	</h1></div>
	</body></html>`)
	value, handled, err := rickBaylessScraper.Fields["title"](ctx)
	if err != nil || !handled {
		t.Fatalf("title: handled=%v err=%v", handled, err)
	}
	if value != "Mango Guacamole" {
		t.Fatalf("title = %q", value)
	}
}

func TestRickBaylessIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-ingredients"><ul>
		<li itemprop="ingredients"><span>3 </span><span>large </span><span>avocados</span></li>
		<li>not an ingredient</li>
	</ul></div>
	</body></html>`)
	value, handled, err := rickBaylessScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, []string{"3 large avocados"}) {
		t.Fatalf("ingredients = %#v", value)
	}
}

func TestRickBaylessInstructionsSkipEmpty(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-instructions">
		<p>  Cut the avocados.  </p>
		<p> </p>
		<p>Mix in <em>2/3</em> of the mango.</p>
	</div>
	</body></html>`)
	value, handled, err := rickBaylessScraper.Fields["instructions"](ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "Cut the avocados.\nMix in 2/3 of the mango."
	if value != want {
		t.Fatalf("instructions = %q, want %q", value, want)
	}
}

func TestRickBaylessYieldsRemovesServingsLabel(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="recipe-servings"><span>Servings:</span> 2 1/2 cups</div>
	</body></html>`)
	value, handled, err := rickBaylessScraper.Fields["yields"](ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "2 cups" {
		t.Fatalf("yields = %q", value)
	}
}
