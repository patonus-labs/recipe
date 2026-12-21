package sites

import (
	"reflect"
	"testing"
)

func TestOliveMagazineCategory(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Brownies","recipeCategory":"Afternoon tea, Dessert"}</script>
	</head><body></body></html>`)
	value, handled, err := oliveMagazineScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	want := []string{"Afternoon tea", "Dessert"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("category = %#v, want %#v", value, want)
	}
}
