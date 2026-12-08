package sites

import (
	"reflect"
	"testing"
)

func TestPaniniHappyFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1 class="entry-title">A &amp; B</h1>
	<div class="hrecipe">
		<img src="//img.test/p.jpg" loading="lazy">
		<img src="//img.test/ignored.jpg" loading="lazy">
	</div>
	<span class="duration">30 min</span>
	<span class="yield">4 sandwiches</span>
	<ul>
		<li class="ingredient"><span class="amount">1 cup</span> flour</li>
		<li class="ingredient">Salt</li>
	</ul>
	<ol>
		<li class="instruction"> Mix. </li>
		<li class="instruction">Bake.</li>
	</ol>
	</body></html>`)

	for field, want := range map[string]any{
		"title":        "A & B",
		"image":        "//img.test/p.jpg",
		"total_time":   30,
		"yields":       "4 sandwiches",
		"ingredients":  []string{"1 cup flour", "Salt"},
		"instructions": "Mix.\nBake.",
		"site_name":    "Panini Happy®",
	} {
		value, handled, err := paniniHappyScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if !reflect.DeepEqual(value, want) {
			t.Fatalf("%s = %#v, want %#v", field, value, want)
		}
	}
}

func TestPaniniHappyMissingDurationAndYield(t *testing.T) {
	ctx := testContext(t, `<html><body><h1 class="entry-title">Empty</h1></body></html>`)
	for _, field := range []string{"total_time", "yields"} {
		value, handled, err := paniniHappyScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if value != nil {
			t.Fatalf("%s = %#v, want nil", field, value)
		}
	}
	value, handled, err := paniniHappyScraper.Fields["image"](ctx)
	if err != nil || !handled {
		t.Fatalf("image: handled=%v err=%v", handled, err)
	}
	if value != "" {
		t.Fatalf("image = %#v, want empty", value)
	}
}
