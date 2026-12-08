package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
)

func TestBitsOfCareyEquipment(t *testing.T) {
	doc, err := dom.Parse([]byte(`<html><body>
		<div class="wprm-recipe-equipment-container">
			<ul>
				<li class="wprm-recipe-equipment-item"><div class="wprm-recipe-equipment-name">1 non stick frying pan</div></li>
				<li class="wprm-recipe-equipment-item"><div class="wprm-recipe-equipment-name">airfryer&#32;<span class="wprm-recipe-equipment-notes">optional</span></div></li>
				<li class="wprm-recipe-equipment-item"><div class="wprm-recipe-equipment-name">Mixing bowls</div></li>
				<li class="wprm-recipe-equipment-item"><div class="wprm-recipe-equipment-name">Mixing bowls</div></li>
				<li class="wprm-recipe-equipment-item"><div class="wprm-recipe-equipment-name">Use <span class="wprm-recipe-equipment-notes">big</span> bowl</div></li>
			</ul>
		</div>
	</body></html>`))
	if err != nil {
		t.Fatal(err)
	}

	value, handled, err := bitsOfCareyScraper.Fields["equipment"](&Context{DOM: doc})
	if err != nil {
		t.Fatal(err)
	}
	if !handled {
		t.Fatal("equipment not handled")
	}
	got, ok := value.([]string)
	if !ok {
		t.Fatalf("value type = %T", value)
	}
	want := []string{
		"1 non stick frying pan",
		"airfryer (note: optional)",
		"Mixing bowls",
		"Usebowl (note: big)",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
