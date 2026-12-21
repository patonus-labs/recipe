package sites

import (
	"reflect"
	"testing"
)

func TestGoodToKnowCategory(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Cupcakes","recipeCategory":"Snack, Packed lunch, Dessert"}</script>
	</head><body></body></html>`)
	value, handled, err := goodToKnowScraper.Fields["category"](ctx)
	if err != nil || !handled {
		t.Fatalf("category: handled=%v err=%v", handled, err)
	}
	want := []string{"Snack", "Packed lunch", "Dessert"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("category = %#v, want %#v", value, want)
	}
}
