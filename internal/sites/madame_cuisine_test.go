package sites

import (
	"reflect"
	"testing"
)

func madameCuisineTestField(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := madameCuisineScraper.Fields[field]
	if fn == nil {
		t.Fatalf("missing field %q", field)
	}
	value, handled, err := fn(ctx)
	if err != nil {
		t.Fatalf("field %q: %v", field, err)
	}
	if !handled {
		t.Fatalf("field %q was not handled", field)
	}
	return value
}

func TestMadameCuisineFields(t *testing.T) {
	ctx := testContext(t, `<html><head><meta name="author" content="Sonja"></head><body>
<h2 class="wprm-recipe-name">Pancakes</h2>
<span class="wprm-recipe-keyword">Eintopf, Gemüseeintopf</span>
<span class="wprm-recipe-cuisine">Amerikanisch, Deutsch</span>
<div class="wprm-recipe-summary">Summary text. </div>
<figure class="wp-block-image"><img src="https://example.com/recipe.jpg"></figure>
<div class="wprm-recipe-equipment-name">Oven</div>
<ul>
<li class="wprm-recipe-ingredient">  1  cup flour  </li>
<li class="wprm-recipe-ingredient"> 2 eggs </li>
</ul>
<div class="wprm-recipe-details wprm-recipe-details-minutes">20<span class="sr-only"> Minuten</span></div>
<div class="wprm-recipe-details wprm-recipe-details-minutes"> 40 </div>
<span class="wprm-recipe-servings">4</span>
<div class="wprm-recipe-instruction-text"> Mix. </div>
<div class="wprm-recipe-instruction-text"> Bake. </div>
</body></html>`)
	checks := map[string]any{
		"author":       "Sonja",
		"title":        "Pancakes",
		"category":     "Eintopf, Gemüseeintopf",
		"cuisine":      "Amerikanisch, Deutsch",
		"description":  "Summary text. ",
		"image":        "https://example.com/recipe.jpg",
		"equipment":    []string{"Oven"},
		"ingredients":  []string{"1  cup flour", "2 eggs"},
		"instructions": "Mix.\nBake.",
		"total_time":   60,
		"yields":       "4 servings",
	}
	for field, want := range checks {
		if got := madameCuisineTestField(t, field, ctx); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}
}

func TestMadameCuisineTotalTimeWithoutDetails(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	if got := madameCuisineTestField(t, "total_time", ctx); got != 0 {
		t.Fatalf("total_time = %#v, want 0", got)
	}
}
