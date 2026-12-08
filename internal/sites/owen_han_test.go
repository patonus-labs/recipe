package sites

import (
	"reflect"
	"testing"
)

func TestOwenHanFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<span class="author-name">Owen Han</span>
	<h1 class="entry-title">Chicken Bacon Ranch</h1>
	<ul><li>Baguette</li><li>1 chicken breast</li></ul>
	<ol><li>Cut the chicken.</li><li>Cook the bacon.</li></ol>
	</body></html>`)

	check := func(field string, want any) {
		t.Helper()
		fn := owenHanScraper.Fields[field]
		if fn == nil {
			t.Fatalf("missing field %q", field)
		}
		value, handled, err := fn(ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if !reflect.DeepEqual(value, want) {
			t.Fatalf("%s = %#v, want %#v", field, value, want)
		}
	}

	check("author", "Owen Han")
	check("title", "Chicken Bacon Ranch")
	check("ingredients", []string{"Baguette", "1 chicken breast"})
	check("instructions_list", []string{"Cut the chicken.", "Cook the bacon."})
	check("instructions", "Cut the chicken.\nCook the bacon.")
	check("total_time", nil)
}
