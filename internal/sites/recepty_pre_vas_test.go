package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestShard5ReceptyPreVasIngredientGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<table class="ingredients-table">
			<tr><td><span class="ingredient-name">Soľ</span><span class="ingredient-amount">1 štipka</span></td></tr>
			<tr><td></td><td><div class="ingredient-heading">NA KVÁSOK</div></td></tr>
			<tr><td><span class="ingredient-name">Droždie</span></td><td><span class="ingredient-amount">0.5 ks</span></td></tr>
			<tr><td><div class="ingredient-heading">NA CESTO</div></td></tr>
			<tr><td><span class="ingredient-name">Múka</span><span class="ingredient-amount">500 g</span></td></tr>
		</table>
	</body></html>`)

	groups := receptyPreVasIngredientGroups(ctx)
	want := []grouping.Group{
		{Purpose: "", Ingredients: []string{"Soľ: 1 štipka"}},
		{Purpose: "NA KVÁSOK", Ingredients: []string{"Droždie: 0.5 ks"}},
		{Purpose: "NA CESTO", Ingredients: []string{"Múka: 500 g"}},
	}
	if !reflect.DeepEqual(groups, want) {
		t.Fatalf("groups = %#v, want %#v", groups, want)
	}
}
