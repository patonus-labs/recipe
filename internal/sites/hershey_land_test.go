package sites

import (
	"reflect"
	"testing"
)

func TestHersheyLandEquipmentDeduplicates(t *testing.T) {
	ctx := testContext(t, `<html><body>
<div class="equipment-item"><span class="h6">Oven</span></div>
<div class="equipment-item"><span class="other">Ignored</span></div>
<div class="equipment-item"><span class="h6">Mixer</span></div>
<div class="equipment-item"><span class="h6">Oven</span></div>
</body></html>`)

	got := shard4Field(t, hersheyLandScraper, "equipment", ctx)
	if !reflect.DeepEqual(got, []string{"Oven", "Mixer"}) {
		t.Fatalf("equipment = %#v", got)
	}
}

func TestHersheyLandInstructionsFiltersStepNames(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"x",
 "recipeInstructions":[
   {"@type":"HowToStep","name":"Step 1","text":"Heat oven."},
   {"@type":"HowToStep","name":"Step 2","text":"Bake."}
 ]}
</script></head><body></body></html>`)

	got := shard4Field(t, hersheyLandScraper, "instructions", ctx)
	if got != "Heat oven.\nBake." {
		t.Fatalf("instructions = %#v", got)
	}
	if got := shard4Field(t, hersheyLandScraper, "author", ctx); got != "Hersheyland" {
		t.Fatalf("author = %#v", got)
	}
	if got := shard4Field(t, hersheyLandScraper, "site_name", ctx); got != "Hersheyland" {
		t.Fatalf("site_name = %#v", got)
	}
}
