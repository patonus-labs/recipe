package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func spisBedreTestContext(t *testing.T, recipeJSON string) *Context {
	t.Helper()
	return testContext(t, `<html><body><div id="app" data-page='{"props":{"recipe":`+recipeJSON+`}}'></div></body></html>`)
}

func TestSpisBedreIngredientGroups(t *testing.T) {
	ctx := spisBedreTestContext(t, `{
		"serving_size": 4,
		"grouped_ingredients": [{
			"title": null,
			"ingredients": [
				{"ingredient_inflection":"default","prefix":null,"suffix":null,"amount":0.5,"unit_id":35,"unit_inflection":"default","ingredient":{"name_singular":"bladselleri","name_plural":"bladselleri"},"unit":{"name_singular":"stilk","name_plural":"stilke","abbreviation":null}},
				{"ingredient_inflection":"default","prefix":null,"suffix":null,"amount":0.5,"unit_id":21,"unit_inflection":"default","ingredient":{"name_singular":"gulerod","name_plural":"gulerødder"},"unit":{"name_singular":"stk.","name_plural":"stk.","abbreviation":"stk."}},
				{"ingredient_inflection":"default","prefix":"ferske","suffix":null,"amount":1,"unit_id":11,"unit_inflection":"default","ingredient":{"name_singular":"makrelfilet","name_plural":"makrelfileter"},"unit":{"name_singular":"gram","name_plural":"gram","abbreviation":"g"}}
			]
		}]
	}`)
	value, handled, err := spisBedreScraper.Fields["ingredient_groups"](ctx)
	if err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{
		Ingredients: []string{"2 stilke bladselleri", "2 gulerødder", "4 g ferske makrelfileter"},
		Purpose:     "",
	}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("groups = %#v, want %#v", value, want)
	}
	ingredients, handled, err := spisBedreScraper.Fields["ingredients"](ctx)
	if err != nil || !handled {
		t.Fatalf("ingredients handled=%v err=%v", handled, err)
	}
	if !reflect.DeepEqual(ingredients, want[0].Ingredients) {
		t.Fatalf("ingredients = %#v", ingredients)
	}
}

func TestSpisBedreFormatAmount(t *testing.T) {
	cases := []struct {
		amount float64
		want   string
	}{
		{0.5, "½"},
		{0.25, "¼"},
		{0.75, "¾"},
		{2.5, "2½"},
		{12.5, "12½"},
		{10.5, "1½"},
		{10.25, "1¼"},
		{50, "50"},
		{2, "2"},
	}
	for _, test := range cases {
		if got := spisBedreFormatAmount(test.amount); got != test.want {
			t.Errorf("spisBedreFormatAmount(%v) = %q, want %q", test.amount, got, test.want)
		}
	}
}

func TestSpisBedreRoundMatchesPython(t *testing.T) {
	if got := spisBedreRound(2.675, 2); got != 2.67 {
		t.Fatalf("round(2.675, 2) = %v, want 2.67", got)
	}
	if got := spisBedreRound(0.625, 2); got != 0.62 {
		t.Fatalf("round(0.625, 2) = %v, want 0.62", got)
	}
}

func TestSpisBedreMetadataFields(t *testing.T) {
	ctx := spisBedreTestContext(t, `{
		"tags": [{"name":"Desserter"},{"name":"Kager"}],
		"serving_size": 2,
		"serving_size_unit_id": 1,
		"grouped_instructions": [{"instructions":[
			{"instruction":"Step one"},{"instruction":""},{"instruction":"Step two"}
		]}],
		"grouped_equipment": [{"equipment":[
			{"name":"Oven"},{"name":"Oven"},{"name":"Bowl"},{"name":""}
		]}],
		"nutrition": {"calories":786.7625,"fat":53.365,"carbohydrates":42.895,"protein":32.8125}
	}`)

	checks := []struct {
		field string
		want  any
	}{
		{"category", "Desserter, Kager"},
		{"equipment", []string{"Oven", "Bowl"}},
		{"instructions", "Step one\nStep two"},
		{"yields", "2 servings"},
		{"nutrients", map[string]string{
			"calories":            "787 kcal",
			"fatContent":          "53 g",
			"carbohydrateContent": "43 g",
			"proteinContent":      "33 g",
		}},
	}
	for _, check := range checks {
		value, handled, err := spisBedreScraper.Fields[check.field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", check.field, handled, err)
		}
		if !reflect.DeepEqual(value, check.want) {
			t.Errorf("%s = %#v, want %#v", check.field, value, check.want)
		}
	}
}

func TestSpisBedreYieldsItemWithoutSingularUnitID(t *testing.T) {
	ctx := spisBedreTestContext(t, `{"serving_size":1,"serving_size_unit_id":null}`)
	value, handled, err := spisBedreScraper.Fields["yields"](ctx)
	if err != nil || !handled {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	if value != "1 item" {
		t.Fatalf("yields = %#v, want %q", value, "1 item")
	}
}
