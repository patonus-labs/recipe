package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestTheCookingGuyGroupsAndInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="richintro w-richtext"><p>Intro <b>text</b></p></div>
	<div class="text-block-7">Makes 2 racks</div>
	<div class="w-layout-vflex card-text-holder ingredients">
		<div class="w-richtext">
			<p><strong>Rub</strong></p>
			<ul><li>2 tbsp chili</li></ul>
			<ul><li>1 lamb rack</li></ul>
		</div>
	</div>
	<div class="w-layout-vflex card-text-holder directions">
		<div class="w-richtext">
			<p><strong>Prep</strong></p>
			<p><strong>★</strong></p>
			<p>Plain paragraph</p>
			<ol><li>Step one</li><li>Step <em>two</em></li></ol>
		</div>
	</div>
	</body></html>`)

	wantGroups := []grouping.Group{
		{Ingredients: []string{"2 tbsp chili"}, Purpose: "Rub"},
		{Ingredients: []string{"1 lamb rack"}},
	}
	value, handled, err := theCookingGuyScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(value, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", value, wantGroups)
	}

	for field, want := range map[string]any{
		"ingredients":  []string{"2 tbsp chili", "1 lamb rack"},
		"instructions": "Prep\nStep one\nStep two",
		"description":  "Intro text",
		"site_name":    "Sam The Cooking Guy",
		"yields":       "2 items",
		"total_time":   nil,
	} {
		value, handled, err := theCookingGuyScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if !reflect.DeepEqual(value, want) {
			t.Fatalf("%s = %#v, want %#v", field, value, want)
		}
	}
}
