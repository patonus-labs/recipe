package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func TestOkokoReceptenIngredientGroupsSplitAtTussenkop(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h2>Ingrediënten</h2>
	<ul>
		<li>1 cup flour</li>
		<li class="tussenkop">voor de saus</li>
		<li>2 tbsp butter</li>
	</ul>
	<h2>Bereiden</h2>
	</body></html>`)
	value, handled, err := okokoReceptenIngredientGroups(ctx)
	if err != nil || !handled {
		t.Fatalf("ingredient_groups: handled=%v err=%v", handled, err)
	}
	want := []grouping.Group{
		{Ingredients: []string{"1 cup flour"}},
		{Ingredients: []string{"2 tbsp butter"}, Purpose: "voor de saus"},
	}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("ingredient_groups = %+v, want %+v", value, want)
	}
}

func TestOkokoReceptenInstructionsMergePreparationSections(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h2>Voorbereiden</h2>
	<p>Prep <em>one</em>.</p>
	<h2>Bereiden</h2>
	<p>Cook.</p>
	<h2>Tips</h2>
	<p>Ignored.</p>
	</body></html>`)
	value, handled, err := okokoReceptenInstructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	want := "Prepone.\nCook."
	if value != want {
		t.Fatalf("instructions = %#v, want %#v", value, want)
	}
}
