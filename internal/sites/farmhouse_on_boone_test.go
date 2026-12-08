package sites

import (
	"reflect"
	"testing"
)

func TestFarmhouseOnBooneEquipmentUsesUniqueAnchorText(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="wprm-recipe-equipment-name"><a href="/one">Oven</a></div>
	<div class="wprm-recipe-equipment-name"><a href="/two">Oven</a><a href="/three">Other</a></div>
	<div class="wprm-recipe-equipment-name"><span>No anchor</span></div>
	<div class="wprm-recipe-equipment-name"><a href="/empty"></a></div>
	<div class="wprm-recipe-equipment-name"><a href="/four"> Whisk </a></div>
	</body></html>`)
	got := farmhouseOnBooneEquipment(ctx)
	want := []string{"Oven", " Whisk "}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
