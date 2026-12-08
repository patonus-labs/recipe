package sites

import (
	"reflect"
	"testing"
)

func TestUnsophisticookEquipmentNormalizesAndDeduplicates(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="mv-create-products-product-name">
			<span>  Butter
			Spreader Knife </span>
		</div>
		<div class="mv-create-products-product-name">Butter Spreader Knife</div>
		<div class="mv-create-products-product-name"> Nordicware Half Sheet Pan Set </div>
	</body></html>`)
	got := unsophisticookEquipment(ctx)
	want := []string{"Butter Spreader Knife", "Nordicware Half Sheet Pan Set"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
