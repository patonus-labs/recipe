package sites

import (
	"reflect"
	"testing"
)

func TestTheModernProperNutrientsRemovesRedundantSuffixes(t *testing.T) {
	ctx := shard4Context(t, `<!doctype html><html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Test","nutrition":{"@type":"NutritionInformation","calories":"379 calories","fatContent":"27 grams fat","saturatedFatContent":"9 grams saturated fat","carbohydrateContent":"4 grams carbohydrates","sugarContent":"1 grams sugar","proteinContent":"30 grams protein","sodiumContent":"530 milligrams sodium","fiberContent":"0 grams fiber","cholesterolContent":"133 milligrams cholesterol","servingSize":"1","transFatContent":"0 grams"}}
</script></head><body></body></html>`)

	got := shard4Field(t, theModernProperScraper, "nutrients", ctx)
	want := map[string]string{
		"calories":            "379",
		"fatContent":          "27 grams",
		"saturatedFatContent": "9 grams",
		"carbohydrateContent": "4 grams",
		"sugarContent":        "1 grams",
		"proteinContent":      "30 grams",
		"sodiumContent":       "530 milligrams",
		"fiberContent":        "0 grams",
		"cholesterolContent":  "133 milligrams",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("nutrients = %#v, want %#v", got, want)
	}
}
