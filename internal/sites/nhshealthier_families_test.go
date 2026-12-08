package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestNHSHealthierFamiliesFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1>Test recipe</h1>
	<div class="bh-recipe__description"><p>Intro</p><p>Prep: 15 mins<br>Cook: 25 mins<br>Serves 6</p></div>
	<div class="bh-recipe-instructions"><ol>
		<li><p> Step one </p></li>
		<li><p>Step <b>two</b></p></li>
	</ol></div>
	<div class="nhsuk-grid-column-one-third">
		<h2>Ingredients</h2>
		<ul><li>1 apple</li><li>2 pears</li></ul>
		<h3>Optional</h3>
		<ul><li>3 plums</li></ul>
	</div>
	</body></html>`)

	for field, want := range map[string]any{
		"author":       "NHS Better Health",
		"title":        "Test",
		"prep_time":    15,
		"cook_time":    25,
		"total_time":   40,
		"yields":       "6 servings",
		"instructions": "Step one\nStep two",
	} {
		value, handled, err := nHSHealthierFamiliesScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if value != want {
			t.Fatalf("%s = %#v, want %#v", field, value, want)
		}
	}

	ctx.Ingredients = []string{"1 apple", "2 pears", "3 plums"}
	value, handled, err := nHSHealthierFamiliesScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	wantGroups := []grouping.Group{
		{Ingredients: []string{"1 apple", "2 pears"}},
		{Ingredients: []string{"3 plums"}, Purpose: "Optional"},
	}
	if !reflect.DeepEqual(value, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, wantGroups)
	}
}
