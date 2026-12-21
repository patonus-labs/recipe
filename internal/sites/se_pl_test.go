package sites

import (
	"os"
	"reflect"
	"testing"
)

func sePlFixture(t *testing.T, name string) *Context {
	t.Helper()
	data, err := os.ReadFile("../../testdata/sites/se.pl/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return testContext(t, string(data))
}

func TestSePlFields(t *testing.T) {
	tests := []struct {
		fixture         string
		wantCategory    []string
		wantIngredients []string
	}{
		{
			fixture:      "sernik-dla-leniwych.html",
			wantCategory: []string{"Ciasta bazowe"},
			wantIngredients: []string{
				"200 g herbatników",
				"80-100 g masła",
				"1 kg gęstego twarogu sernikowego z wiaderka",
				"6 jajek",
				"120 g drobnego cukru",
				"1 opakowanie cukru wanilinowego, około 16 g",
				"1 łyżeczka ekstraktu waniliowego",
				"200 g białej czekolady",
				"100 ml śmietanki 30%",
				"1 opakowanie budyniu waniliowego bez cukru, około 40 g",
				"1 płaska łyżka mąki pszennej tortowej",
				"100 g białej czekolady",
				"40 ml śmietanki 30%",
				"2–3 łyżki posiekanych pistacji lub pokruszonych malin liofilizowanych",
			},
		},
		{
			fixture:      "babka-na-oleju.html",
			wantCategory: []string{"Ciasta bazowe"},
			wantIngredients: []string{
				"4 duże jajka",
				"15 dag mąki pszennej tortowej",
				"10 dag cukru",
				"125 ml oleju rzepakowego lub słonecznikowego",
				"2 łyżeczki ciemnego kakao",
				"1 łyżeczka proszku do pieczenia",
				"opcjonalnie: łyżka jogurtu dla jeszcze większej wilgotności",
				"opcjonalnie: 1 łyżeczka ekstraktu waniliowego albo odrobina skórki cytrynowej",
				"cukier puder do oprószenia",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.fixture, func(t *testing.T) {
			ctx := sePlFixture(t, test.fixture)

			if value, handled, err := sePlScraper.Fields["category"](ctx); err != nil || !handled || !reflect.DeepEqual(value, test.wantCategory) {
				t.Fatalf("category: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := sePlScraper.Fields["ingredients"](ctx); err != nil || !handled || !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients: value=%#v handled=%v err=%v", value, handled, err)
			}
		})
	}
}
