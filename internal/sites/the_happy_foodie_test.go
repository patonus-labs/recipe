package sites

import (
	"reflect"
	"testing"
)

func TestShard5TheHappyFoodieIngredients(t *testing.T) {
	ctx := testContext(t, `<html><body><div class="hf-ingredients__container"><table>
		<tr class="heading"><th></th><th>For the sauce:</th></tr>
		<tr class="spacer"></tr>
		<tr><td>150ml</td><td>red wine</td></tr>
		<tr><td></td><td>Salt and pepper</td></tr>
	</table></div></body></html>`)
	want := []string{"150ml red wine", "Salt and pepper"}
	if got := theHappyFoodieIngredients(ctx); !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}
