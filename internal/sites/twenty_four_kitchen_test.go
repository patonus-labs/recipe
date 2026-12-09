package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestTwentyFourKitchenInstructionsMergeFormats(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="preparation-step"><div class="field--name-field-text">Stap: ignored</div><div class="field--name-field-text">Chop.</div></div>
	<div class="preparation-text">
		<p>Stap 1: Mix.</p>
		<p>Bake.</p>
		<p>Stap 2:</p>
	</div>
	</body></html>`)
	value, handled, err := twentyFourKitchenInstructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "Chop.\nMix.\nBake."
	if value != want {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
}

func TestTwentyFourKitchenDeduplicatesFormats(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="preparation-step"><div class="field--name-field-text">Mix.</div></div>
	<div class="preparation-text"><p>Mix.</p><p>Bake.</p></div>
	</body></html>`)
	value, handled, err := twentyFourKitchenInstructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "Mix.\nBake." {
		t.Fatalf("instructions = %#v", value)
	}
}

func TestTwentyFourKitchenDropsTitlePurpose(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Pizza",
	 "recipeIngredient":["dough","cheese"],"recipeInstructions":[]}
	</script></head><body>
	<h3 class="ingredient-list-title">Pizza</h3>
	<ul><li class="recipe-ingredient">dough</li><li class="recipe-ingredient">cheese</li></ul>
	</body></html>`)
	value, handled, err := twentyFourKitchenIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{{Ingredients: []string{"dough", "cheese"}}}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}
