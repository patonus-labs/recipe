package sites

import (
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/dom"
)

func TestTheKitchenMagPieEquipment(t *testing.T) {
	tests := []struct {
		name string
		html string
		want []string
	}{
		{
			name: "csv deduplicated case-insensitively",
			html: `<html><body><div class="wprm-recipe-details-container"><dl><dt>Equipment</dt><dd>9-inch springform pan, mixer, Mixer, whisk</dd></dl></div></body></html>`,
			want: []string{"9-inch springform pan", "mixer", "whisk"},
		},
		{
			name: "dt text must match exactly",
			html: `<html><body><div class="wprm-recipe-details-container"><dl><dt>Equipment </dt><dd>mixer</dd></dl></div></body></html>`,
			want: []string{},
		},
		{
			name: "next dd sibling required",
			html: `<html><body><div class="wprm-recipe-details-container"><dl><dt>Equipment</dt><dt>Notes</dt></dl></div></body></html>`,
			want: []string{},
		},
		{
			name: "details container required",
			html: `<html><body><dl><dt>Equipment</dt><dd>mixer</dd></dl></body></html>`,
			want: []string{},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			doc, err := dom.Parse([]byte(test.html))
			if err != nil {
				t.Fatal(err)
			}
			value, handled, err := theKitchenMagPieScraper.Fields["equipment"](&Context{HTML: []byte(test.html), DOM: doc})
			if err != nil || !handled {
				t.Fatalf("equipment: handled=%v err=%v", handled, err)
			}
			got := value.([]string)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("equipment = %#v, want %#v", got, test.want)
			}
		})
	}
}
