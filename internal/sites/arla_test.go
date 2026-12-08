package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestArlaIngredientGroupsCapitalizesNames(t *testing.T) {
	ctx := shard4Context(t, `<html><body>
<div class="c-recipe__ingredients-group">
  <h3> Dressing: </h3>
  <table><tr><th>salt and pepper</th><td>1 tsp</td></tr>
  <tr><th>Salt</th><td></td></tr></table>
</div>
<div class="c-recipe__ingredients-group">
  <table><tr><th>pepper</th><td>2</td></tr></table>
</div>
</body></html>`)

	groups := shard4Field(t, arlaScraper, "ingredient_groups", ctx)
	want := []grouping.Group{
		{Ingredients: []string{"1 tsp Salt and pepper", "Salt"}, Purpose: "Dressing:"},
		{Ingredients: []string{"2 Pepper"}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}

func TestArlaInstructionsFiltersPlaceholderTitles(t *testing.T) {
	ctx := shard4Context(t, `<!doctype html><html><head><script type="application/ld+json">`+
		`{"@context":"https://schema.org","@type":"Recipe","name":"Test","recipeInstructions":"First step\nFörsta instruktionen\nNästa instruktion\nSecond step"}`+ //nolint:misspell // Swedish fixture
		`</script></head><body></body></html>`)

	got := shard4Field(t, arlaScraper, "instructions", ctx)
	want := "First step\nSecond step"
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
