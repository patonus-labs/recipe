package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestMollyBazHeroFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="fl-row recipe-hero" data-node="hero">
		<div class="fl-module fl-module-heading" data-node="title"><h1> Toona   Melt </h1></div>
		<div class="fl-module fl-module-heading" data-node="yield">SERVES: 2</div>
		<div class="fl-module fl-module-rich-text" data-node="description"><p>A rich description</p></div>
		<div class="fl-module fl-module-heading" data-node="time">Total Time: 1 hr 5 min</div>
	</div>
	</body></html>`)

	for field, want := range map[string]any{
		"title":       "Toona Melt",
		"yields":      "2 servings",
		"description": "A rich description",
		"total_time":  65,
	} {
		value, handled, err := mollyBazScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if value != want {
			t.Fatalf("%s = %#v, want %#v", field, value, want)
		}
	}
}

func TestMollyBazIngredientColumnAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="fl-row" data-node="single"><div class="fl-col-group"><div class="fl-col">One column</div></div></div>
	<div class="fl-row" data-node="ingredients">
		<div class="fl-col-group">
			<div class="fl-col">
				<div class="fl-module fl-module-heading" data-node="produce">Produce</div>
				<div class="fl-module fl-module-rich-text" data-node="produce-items"><ul><li>1 lemon</li><li> 2  limes </li></ul></div>
				<div class="fl-module fl-module-heading" data-node="pantry">Pantry</div>
				<div class="fl-module fl-module-rich-text" data-node="pantry-items"><ul><li>Salt</li></ul></div>
			</div>
			<div class="fl-col"><div class="fl-module" data-node="aside">Aside</div></div>
		</div>
	</div>
	<div class="instructions"><div class="fl-rich-text">
		<h3>1. Prep</h3>
		<ul><li>Chop</li><li>Mix</li></ul>
		<h2>2. Bake</h2>
		<ul><li>Bake</li></ul>
		<p>Ignored</p>
	</div></div>
	<div class="fl-module"><span class="fl-heading-text">Filed Under: <a href="/sandos/">Sandos</a></span></div>
	</body></html>`)

	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 lemon", "2 limes"}, Purpose: "Produce"},
		{Ingredients: []string{"Salt"}, Purpose: "Pantry"},
	}
	value, handled, err := mollyBazScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, wantGroups)
	}

	value, _, err = mollyBazScraper.Fields["ingredients"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"1 lemon", "2 limes", "Salt"}; !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredients = %#v, want %#v", value, want)
	}

	value, _, err = mollyBazScraper.Fields["instructions"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if want := "1. Prep\nChop\nMix\n2. Bake\nBake"; value != want {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}

	value, _, err = mollyBazScraper.Fields["category"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if value != "Sandos" {
		t.Fatalf("category = %#v", value)
	}
}
