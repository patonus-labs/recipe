package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestGoodHousekeepingInstructionsTrimsStepPrefixes(t *testing.T) {
	ctx := testContext(t, `<html><body><ul class="directions"><li>
<p>Step 1 Do this.</p><p>Step 2 Do that.</p>
</li></ul></body></html>`)

	got := shard4Field(t, goodHousekeepingScraper, "instructions", ctx)
	if got != "Do this.\nDo that." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestGoodHousekeepingInstructionsNestedListSkipsStyle(t *testing.T) {
	ctx := testContext(t, `<html><body><ul class="directions"><li>
<style>.css-x{display:block;}</style>
<ol><li>Step 1 Make the sponge.</li><li>Step 2 Bake it.</li></ol>
</li></ul></body></html>`)

	got := shard4Field(t, goodHousekeepingScraper, "instructions", ctx)
	if got != "Make the sponge.\nBake it." {
		t.Fatalf("instructions = %#v", got)
	}
}

func TestGoodHousekeepingNutrients(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="recipe-body-content">
<h2>Per serving:</h2>
<ul><li>Calories: 222</li><li>Total fat: 20g</li><li>Saturates: 15g</li>
<li>Carbs: 8g</li><li>Total sugars: 6g</li></ul>
<p>Fibre: 5g</p><p>Protein: 31g</p>
</div></body></html>`)

	got := shard4Field(t, goodHousekeepingScraper, "nutrients", ctx)
	want := map[string]string{
		"calories":            "222",
		"fatContent":          "20g",
		"saturatedFatContent": "15g",
		"carbohydrateContent": "8g",
		"sugarContent":        "6g",
		"fiberContent":        "5g",
		"proteinContent":      "31g",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}
}

func TestGoodHousekeepingKeywordsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"x",
 "keywords":["dinner","meta: value"],
 "recipeIngredient":["1 cup flour"]}
</script></head><body>
<div class="ingredients-body"><h3>For the base</h3>
<ul class="ingredient-lists"><li>1 cup flour</li></ul></div>
</body></html>`)

	keywords := shard4Field(t, goodHousekeepingScraper, "keywords", ctx)
	if !reflect.DeepEqual(keywords, []string{"dinner"}) {
		t.Fatalf("keywords = %#v", keywords)
	}
	groups := shard4Field(t, goodHousekeepingScraper, "ingredient_groups", ctx)
	want := []grouping.Group{{Ingredients: []string{"1 cup flour"}, Purpose: "For the base"}}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}
