package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestMaryBerryFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="RecipeOverview">
	  <div class="ImCellIm" style="background-image: url('/media/recipes/42_pageImage.jpg');"></div>
	  <div class="CourseList">
	    <a href="/recipes/#5">First Courses</a>
	    <a href="/recipes/#7" class="Active">Baking</a>
	  </div>
	  <h1>Classic Special Scones</h1>
	  <div class="Description">The secret of a good scone.</div>
	</div>
	<ul class="IngredientsList">
	  <li>225g self-raising flour</li>
	  <li>50g butter</li>
	</ul>
	<div class="NumberedList"><ul>
	  <li class="Item"><div><div class="Number">1</div></div><div>Preheat the oven.</div></li>
	  <li class="Heading"><h3><span>Variation</span></h3></li>
	  <li class="Item"><div><div class="Number">1</div></div><div>Use brown sugar.</div></li>
	</ul></div>
	</body></html>`)
	ctx.URL = "https://maryberry.co.uk/recipes/recipe/classic-special-scones"

	if got := maryBerryField(t, "title", ctx); got != "Classic Special Scones" {
		t.Fatalf("title = %v", got)
	}
	if got := maryBerryField(t, "description", ctx); got != "The secret of a good scone." {
		t.Fatalf("description = %v", got)
	}
	if got := maryBerryField(t, "image", ctx); got != "https://maryberry.co.uk/media/recipes/42_pageImage.jpg" {
		t.Fatalf("image = %v", got)
	}
	if got := maryBerryField(t, "category", ctx); !reflect.DeepEqual(got, []string{"Baking"}) {
		t.Fatalf("category = %#v", got)
	}
	if got := maryBerryField(t, "ingredients", ctx); !reflect.DeepEqual(got, []string{
		"225g self-raising flour", "50g butter",
	}) {
		t.Fatalf("ingredients = %#v", got)
	}
	wantSteps := []schema.Instruction{
		{Text: "Preheat the oven.", Kind: "step"},
		{Name: "Variation", Text: "Use brown sugar.", Kind: "step"},
	}
	if got := maryBerryField(t, "instructions", ctx); !reflect.DeepEqual(got, wantSteps) {
		t.Fatalf("instructions = %#v, want %#v", got, wantSteps)
	}
}

func maryBerryField(t *testing.T, field string, ctx *Context) any {
	t.Helper()
	fn := maryBerryScraper.Fields[field]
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
