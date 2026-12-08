package sites

import (
	"reflect"
	"testing"
)

func TestProjectGezondFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<script>var dataLayer_content = {"pagePostType":"recipe","pageCategory":["altijd-lekker","diner","kerst"],"pagePostAuthor":"Nineke"};</script>
	<details class="nutritions"><div class="nutrition" itemprop="calories"><dt>428</dt><dd>Kcal</dd></div>
	<div class="nutrition" itemprop="fiberContent"><dt>8 <span>gram</span></dt><dd>Vezels</dd></div></details>
	</body></html>`)

	check := func(field string, want any) {
		t.Helper()
		fn := projectGezondScraper.Fields[field]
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

	check("author", "Project Gezond")
	check("category", []string{"altijd-lekker", "diner", "kerst"})
	check("nutrients", map[string]string{"calories": "428", "fiberContent": "8gram"})
	check("ratings", nil)
	check("cuisine", nil)

	missing := testContext(t, `<html><body><script>var dataLayer_content = {"pagePostType":"recipe"};</script></body></html>`)
	value, handled, err := projectGezondScraper.Fields["category"](missing)
	if err != nil || !handled || value != nil {
		t.Fatalf("category without pageCategory = %#v handled=%v err=%v", value, handled, err)
	}
}
