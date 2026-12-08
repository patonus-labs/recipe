package sites

import (
	"reflect"
	"testing"
)

func TestRealMomNutritionEquipmentStripsTextNodes(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<ul class="mv-create-products-list">
		<div class="mv-create-products-product-name">Whisk <span>stainless</span></div>
		<div class="mv-create-products-product-name"> Bowl </div>
	</ul>
	</body></html>`)
	got := realMomNutritionEquipment(ctx)
	want := []string{"Whiskstainless", "Bowl"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
