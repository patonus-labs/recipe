package sites

import (
	"reflect"
	"testing"
)

func TestDrinkoteketIngredientsStopsAtSeparator(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<ul class="ingredients">
			<li><span> 4 cl <a><span>Tequila</span></a></span></li>
			<li class="separator">Instructions</li>
			<li><span> 2 cl Lime</span></li>
		</ul>
	</body></html>`)
	got := drinkoteketIngredients(ctx)
	want := []string{"4 cl Tequila"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ingredients = %#v, want %#v", got, want)
	}
}

func TestDrinkoteketEquipmentAndYields(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="rbs-img-content"> Martiniglas </div>
		<div class="rbs-img-content">Shaker</div>
	</body></html>`)
	equipment, handled, err := drinkoteketScraper.Fields["equipment"](ctx)
	if err != nil || !handled {
		t.Fatalf("equipment: handled=%v err=%v", handled, err)
	}
	if got, want := equipment.([]string), []string{"Martiniglas", "Shaker"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
	value, handled, err := drinkoteketScraper.Fields["yields"](ctx)
	if err != nil || !handled || value != "" {
		t.Fatalf("yields = %#v handled=%v err=%v", value, handled, err)
	}
}
