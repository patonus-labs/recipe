package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/grouping"
)

func xiachufangTestField(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := xiachufangScraper.Fields[field]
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

func TestXiachufangIngredientsAndGroups(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="ings"><table>
<tr class="delimiter"><td class="name">Dough</td><td class="unit"></td></tr>
<tr><td class="name"><a>Flour</a></td><td class="unit">150 g</td></tr>
<tr><td class="name">Salt</td></tr>
<tr class="delimiter"><td class="name">Filling</td><td class="unit"></td></tr>
<tr><td class="name">Sugar</td><td class="unit">1 tbsp</td></tr>
</table></div></body></html>`)
	wantIngredients := []string{"150 g Flour", "Salt", "1 tbsp Sugar"}
	if got := xiachufangTestField(t, "ingredients", ctx); !reflect.DeepEqual(got, wantIngredients) {
		t.Fatalf("ingredients = %#v, want %#v", got, wantIngredients)
	}

	ctx.Ingredients = wantIngredients
	wantGroups := []grouping.Group{
		{Ingredients: []string{"150 g Flour", "Salt"}, Purpose: "Dough"},
		{Ingredients: []string{"1 tbsp Sugar"}, Purpose: "Filling"},
	}
	if got := xiachufangTestField(t, "ingredient_groups", ctx); !reflect.DeepEqual(got, wantGroups) {
		t.Fatalf("ingredient_groups = %#v, want %#v", got, wantGroups)
	}
}

func TestXiachufangTextFields(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">{"@type":"Recipe","keywords":[" A &amp; B ","C"]}</script></head><body>
<h1 class="page-title">  Title  </h1>
<div class="author"><a href="/cook/1"><img src="x"> &nbsp;Cook </a></div>
<div class="recipe-cats"><a> Dinner </a><a>Quick</a></div>
<div class="desc">A <b>B</b> C</div>
<div class="tip"> Tip &amp; more </div>
<div class="steps"><ol>
<li><p class="text"> First step. </p></li>
<li><p class="text">   </p></li>
<li><p class="text">Second.</p></li>
</ol></div>
</body></html>`)
	checks := map[string]any{
		"title":        "Title",
		"author":       "Cook",
		"category":     "Dinner, Quick",
		"description":  "ABC\n[小贴士]: Tip & more",
		"instructions": "First step.\nSecond.",
		"keywords":     []string{"A & B", "C"},
	}
	for field, want := range checks {
		if got := xiachufangTestField(t, field, ctx); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s = %#v, want %#v", field, got, want)
		}
	}
	if got := xiachufangTestField(t, "language", ctx); got != "zh-CN" {
		t.Fatalf("language = %#v", got)
	}
	if got := xiachufangTestField(t, "site_name", ctx); got != "下厨房" {
		t.Fatalf("site_name = %#v", got)
	}
	if got := xiachufangTestField(t, "total_time", ctx); got != nil {
		t.Fatalf("total_time = %#v", got)
	}
	if got := xiachufangTestField(t, "yields", ctx); got != nil {
		t.Fatalf("yields = %#v", got)
	}
}

func TestXiachufangKeywordsMissing(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	if got := xiachufangTestField(t, "keywords", ctx); got != nil {
		t.Fatalf("keywords = %#v, want nil", got)
	}
}
