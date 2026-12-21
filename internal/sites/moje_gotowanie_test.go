package sites

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

func loadMojeGotowanieFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestMojeGotowanieIngredientsFixtures(t *testing.T) {
	tests := []struct {
		name string
		html string
		want []string
	}{
		{
			name: "sernik-baskijski.html",
			html: "../../testdata/sites/mojegotowanie.pl/sernik-baskijski.html",
			want: []string{
				"750 g serek śmietankowy",
				"250 g mascarpone",
				"500 ml śmietana 36%",
				"6 szt. jajka",
				"250 g cukier",
				"4 g sól morska",
				"5 ml ekstrakt waniliowy",
			},
		},
		{
			name: "zupa-klopsowa.html",
			html: "../../testdata/sites/mojegotowanie.pl/zupa-klopsowa.html",
			want: []string{
				"1 szt. seler",
				"3 szt. marchewka",
				"1 szt. cebula",
				"2 szt. pietruszka",
				"1 szt. por",
				"2 szt. liść laurowy",
				"1 gałązka lubczyk",
				"4 szt. ziele angielskie",
				"400 g mięso mielone",
				"1 łyżeczka sól",
				"0.5 łyżeczki pieprz czarny",
				"0.5 łyżeczki czosnek granulowany",
				"0.75 łyżeczki słodka papryka",
				"2 łyżki stołowe kasza manna",
				"1 szt. jajka",
				"60 g mąka pszenna",
				"400 g ziemniaki",
				"200 g kwaśna śmietana",
				"0.5 pęczka koperek",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testContext(t, loadMojeGotowanieFixture(t, test.html))
			value, handled, err := mojeGotowanieScraper.Fields["ingredients"](ctx)
			if err != nil || !handled {
				t.Fatalf("ingredients: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.want) {
				t.Fatalf("ingredients = %#v, want %#v", value, test.want)
			}
			for _, item := range value.([]string) {
				if strings.Contains(item, " of ") {
					t.Fatalf("ingredient still contains schema separator: %q", item)
				}
			}
		})
	}
}
