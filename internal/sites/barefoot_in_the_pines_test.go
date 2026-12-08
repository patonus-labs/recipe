package sites

import (
	"reflect"
	"testing"
)

func TestBarefootInThePinesNutrients(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="mv-create-nutrition-box">
		<span class="mv-create-nutrition-item"><span class="mv-create-nutrition-label">Calories:</span> 139</span>
		<span class="mv-create-nutrition-item"><span class="mv-create-nutrition-label">Total Fat:</span> 7g</span>
		<span class="mv-create-nutrition-item"><span class="mv-create-nutrition-label">Yield:</span> 4</span>
	</div>
	</body></html>`)
	value, handled, err := barefootInThePinesNutrients(ctx)
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
	want := map[string]string{"calories": "139", "fatContent": "7g"}
	if !reflect.DeepEqual(value, want) {
		t.Fatalf("nutrients = %#v, want %#v", value, want)
	}
}

func TestBarefootInThePinesNutrientsMissingBox(t *testing.T) {
	ctx := testContext(t, `<html><body><p>No nutrition.</p></body></html>`)
	_, handled, err := barefootInThePinesNutrients(ctx)
	if err != nil || !handled {
		t.Fatalf("nutrients: handled=%v err=%v", handled, err)
	}
}
