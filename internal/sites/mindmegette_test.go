package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestMindmegetteTitleAndGroups(t *testing.T) {
	ctx := shard4Context(t, `<!doctype html><html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Rákóczi | Mindmegette.hu | Mindmegette.hu","recipeIngredient":["2 ek Zsír","1 kg Burgonya"],"recipeInstructions":"1. lépés\nElső\n2. LÉPÉS\nMásodik"}
</script></head><body>
<div class="ingredients-wrapper">
  <div class="ingredients-group">Hozzávalók:</div>
  <div class="ingredients-meta">2 ek zsír</div>
  <div class="ingredients-meta">1 kg burgonya</div>
</div>
</body></html>`)

	title := shard4Field(t, mindmegetteScraper, "title", ctx)
	if title != "Rákóczi" {
		t.Fatalf("title = %q", title)
	}

	groups := shard4Field(t, mindmegetteScraper, "ingredient_groups", ctx)
	wantGroups := []grouping.Group{{
		Ingredients: []string{"2 ek Zsír", "1 kg Burgonya"},
		Purpose:     "Hozzávalók:",
	}}
	if !reflect.DeepEqual(groups, wantGroups) {
		t.Fatalf("groups = %#v, want %#v", groups, wantGroups)
	}

	instructions := shard4Field(t, mindmegetteScraper, "instructions", ctx)
	if instructions != "Első\nMásodik" {
		t.Fatalf("instructions = %q", instructions)
	}
}
