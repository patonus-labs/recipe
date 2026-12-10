package grouping

import (
	"reflect"
	"strings"
	"testing"
)

func TestOptimalAssignmentMaximizesTotal(t *testing.T) {
	scores := [][]float64{
		{0.9, 1.0},
		{0.8, 0.0},
	}
	if got := optimalAssignment(scores); !reflect.DeepEqual(got, []int{1, 0}) {
		t.Fatalf("assignment = %v, want [1 0]", got)
	}
}

func TestOptimalAssignmentEmpty(t *testing.T) {
	if got := optimalAssignment(nil); got != nil {
		t.Fatalf("assignment = %v, want nil", got)
	}
}

const wprmHTML = `<!doctype html>
<html><body>
<div class="wprm-recipe-ingredients-container">
  <div class="wprm-recipe-ingredient-group">
    <h4 class="wprm-recipe-group-name">For the marinade</h4>
    <ul class="wprm-recipe-ingredients">
      <li class="wprm-recipe-ingredient">2 tbsp soy sauce</li>
      <li class="wprm-recipe-ingredient">1 tsp honey</li>
    </ul>
  </div>
  <div class="wprm-recipe-ingredient-group">
    <h4 class="wprm-recipe-group-name">For the sauce</h4>
    <ul class="wprm-recipe-ingredients">
      <li class="wprm-recipe-ingredient">3 cloves garlic</li>
      <li class="wprm-recipe-ingredient">1 cup rice</li>
    </ul>
  </div>
</div>
</body></html>`

func TestDefaultWPRMGrouping(t *testing.T) {
	ingredients := []string{
		"2 tbsp soy sauce",
		"1 tsp honey",
		"3 cloves garlic",
		"1 cup rice",
	}
	got, err := Default(ingredients, []byte(wprmHTML))
	if err != nil {
		t.Fatal(err)
	}
	want := []Group{
		{Ingredients: []string{"2 tbsp soy sauce", "1 tsp honey"}, Purpose: "For the marinade"},
		{Ingredients: []string{"3 cloves garlic", "1 cup rice"}, Purpose: "For the sauce"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

const tastyHTML = `<!doctype html>
<html><body>
<div class="tasty-recipes-ingredients">
  <div class="tasty-recipes-ingredients-body">
    <p><strong>For the salad</strong></p>
    <ul>
      <li>2 cups lettuce</li>
      <li>1 tomato</li>
    </ul>
    <p><strong>For the dressing</strong></p>
    <ul>
      <li>2 tbsp olive oil</li>
      <li>1 tbsp vinegar</li>
    </ul>
  </div>
</div>
</body></html>`

func TestDefaultTastyGrouping(t *testing.T) {
	ingredients := []string{"2 cups lettuce", "1 tomato", "2 tbsp olive oil", "1 tbsp vinegar"}
	got, err := Default(ingredients, []byte(tastyHTML))
	if err != nil {
		t.Fatal(err)
	}
	want := []Group{
		{Ingredients: []string{"2 cups lettuce", "1 tomato"}, Purpose: "For the salad"},
		{Ingredients: []string{"2 tbsp olive oil", "1 tbsp vinegar"}, Purpose: "For the dressing"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestDefaultNoSelectors(t *testing.T) {
	ingredients := []string{"1 cup flour", "2 eggs"}
	got, err := Default(ingredients, []byte(`<html><body><p>No groups here.</p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	want := []Group{{Ingredients: ingredients}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestWithSelectorsCustom(t *testing.T) {
	html := `<html><body>
<div class="ingredients">
  <h3>Dough</h3>
  <ul>
    <li class="ingredient">1 cup flour</li>
    <li class="ingredient">2 eggs</li>
  </ul>
</div>
</body></html>`

	got, err := WithSelectors(
		[]string{"1 cup flour", "2 eggs"},
		[]byte(html),
		"h3",
		"li.ingredient",
	)
	if err != nil {
		t.Fatal(err)
	}
	want := []Group{{Ingredients: []string{"1 cup flour", "2 eggs"}, Purpose: "Dough"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestDefaultCountMismatchReturnsError(t *testing.T) {
	_, err := Default([]string{"2 tbsp soy sauce", "1 tsp honey", "3 cloves garlic"}, []byte(wprmHTML))
	if err == nil {
		t.Fatal("expected count mismatch error")
	}
	if !strings.Contains(err.Error(), "grouped ingredients") {
		t.Fatalf("error = %q, want grouped ingredients message", err)
	}
}

func TestDefaultOrderingAndEmptyGroupQuirks(t *testing.T) {
	html := `<html><body>
<div class="wprm-recipe-ingredients">
  <ul>
    <li class="wprm-recipe-ingredient">1 tsp salt</li>
  </ul>
  <div class="wprm-recipe-ingredient-group">
    <h4>For the sauce</h4>
    <ul>
      <li class="wprm-recipe-ingredient">1 cup stock</li>
    </ul>
  </div>
  <div class="wprm-recipe-ingredient-group">
    <h4>Empty heading</h4>
  </div>
</div>
</body></html>`

	got, err := Default([]string{"1 tsp salt", "1 cup stock"}, []byte(html))
	if err != nil {
		t.Fatal(err)
	}
	want := []Group{
		{Ingredients: []string{"1 tsp salt"}, Purpose: ""},
		{Ingredients: []string{"1 cup stock"}, Purpose: "For the sauce"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestGroupingUsesOriginalIngredientStrings(t *testing.T) {
	html := `<html><body>
<div class="wprm-recipe-ingredient-group">
  <h4>Batter</h4>
  <ul>
    <li class="wprm-recipe-ingredient">1/2 cup milk</li>
  </ul>
</div>
</body></html>`

	got, err := Default([]string{"½ cup milk"}, []byte(html))
	if err != nil {
		t.Fatal(err)
	}
	want := []Group{{Ingredients: []string{"½ cup milk"}, Purpose: "Batter"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups = %#v, want %#v", got, want)
	}
}

func TestGroupingAssignmentIsOneToOne(t *testing.T) {
	html := `<html><body>
<div class="wprm-recipe-ingredient-group">
  <h4>Seasoning</h4>
  <ul>
    <li class="wprm-recipe-ingredient">1 tsp salt</li>
    <li class="wprm-recipe-ingredient">1 tsp salt</li>
  </ul>
</div>
</body></html>`

	got, err := Default([]string{"1 tsp salt", "1 tsp sugar"}, []byte(html))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("groups = %#v, want one group", got)
	}
	counts := map[string]int{}
	for _, ingredient := range got[0].Ingredients {
		counts[ingredient]++
	}
	if counts["1 tsp salt"] != 1 || counts["1 tsp sugar"] != 1 {
		t.Fatalf("ingredients = %v, want each target exactly once", got[0].Ingredients)
	}
}

func TestGroupingItemLimit(t *testing.T) {
	t.Parallel()
	ingredients := make([]string, maxGroupingItems+1)
	for i := range ingredients {
		ingredients[i] = "ingredient"
	}
	html := "<h4>Group</h4><ul>" + strings.Repeat("<li>ingredient</li>", len(ingredients)) + "</ul>"
	if _, err := WithSelectors(ingredients, []byte(html), "h4", "li"); err == nil {
		t.Fatalf("WithSelectors accepted %d ingredients, want limit error", len(ingredients))
	}
}
