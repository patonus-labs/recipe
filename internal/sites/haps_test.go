package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func hapsFixture(t *testing.T, name string) *Context {
	t.Helper()
	data, err := os.ReadFile("../../testdata/sites/haps.pl/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return testContext(t, string(data))
}

func TestHapsFields(t *testing.T) {
	tests := []struct {
		fixture         string
		wantTitle       string
		wantDescription string
		wantImage       string
		wantCategory    []string
		wantIngredients []string
		wantStepCount   int
		wantFirstStep   string
	}{
		{
			fixture:         "fasolka-po-bretonsku.html",
			wantTitle:       "Fasolka po bretońsku",
			wantDescription: "Fasolka po bretońsku",
			wantImage:       "https://bi.im-g.pl/im/56/8d/c8/z13143382Q,Fasolka-po-bretonsku.jpg",
			wantCategory:    []string{"Dania główne"},
			wantIngredients: []string{
				"Fasola biała z puszki - 50 dag Piękny Jaś",
				"Boczek wędzony - 25 dag",
				"Kiełbasa - 30 dag",
				"Koncentrat pomidorowy - 3 łyżki",
				"Cukier - 1 łyżeczka",
				"Liść laurowy - 1",
				"Ziele angielskie - 2 ziarenka",
				"Sól - do smaku",
				"Pieprz czarny mielony - do smaku",
				"Czosnek - 1-2 ząbki",
				"Majeranek suszony - 1 łyżeczka",
				"Smalec - 1 łyżka",
				"Mąka pszenna - 1 łyżka",
			},
			wantStepCount: 1,
			wantFirstStep: "Fasolę zalej wodą i odstaw na całą noc. Na drugi dzień odlej wodę, w której fasola się moczyła, zalej świeżą wodą i gotuj do miękkości razem z liściem laurowym, zielem angielskim, pokrojonym boczkiem i kiełbaską. Gdy fasola będzie zupełnie miękka, przypraw ją do smaku cukrem, solą, pieprzem i majerankiem. Zasmaż mąkę na smalcu, dodaj do fasolki, przypraw roztartym czosnkiem. Uwaga: zamiast smalcu możesz użyć masła.",
		},
		{
			fixture:         "kielbasa-na-ziemniakach.html",
			wantTitle:       "Kiełbasę układam na ziemniakach i polewam specjalnym sosem. Obiad znika do ostatniego kęsa",
			wantDescription: "Co zrobić z dużą ilością kiełbasy? Zamiast smażyć ją na patelni lub dodawać do jajecznicy, warto wypróbować mniej oczywisty przepis na obiad. Tym razem dobrze znany produkt zyska słodko-pikantny posmak i apetyczną, rumianą skórkę. Wszystko za sprawą dodatku, który prawdopodobnie masz w swojej kuchni.",
			wantImage:       "https://bi.im-g.pl/im/81/a5/1f/z33182593IER,Kielbasa--jablka-i-ziemniaki-z-jednej-blachy.jpg",
			wantCategory:    []string{"Jak przygotować"},
			wantIngredients: []string{
				"500 g surowej białej kiełbasy",
				"700 g ziemniaków",
				"250 g cebuli",
				"300 g twardych, kwaśnych jabłek",
				"30 g oleju rzepakowego",
				"łyżeczka suszonego majeranku",
				"1/2 łyżeczki suszonego tymianku",
				"1/2 łyżeczki soli",
				"1/4 łyżeczki mielonego czarnego pieprzu.",
				"40 g musztardy francuskiej lub sarepskiej",
				"30 g miodu.",
			},
			wantStepCount: 8,
			wantFirstStep: "Rozgrzej piekarnik do 200 stopni Celsjusza, ustawiając grzanie górne i dolne. Blachę wyłóż papierem do pieczenia.",
		},
	}
	for _, test := range tests {
		t.Run(test.fixture, func(t *testing.T) {
			ctx := hapsFixture(t, test.fixture)

			if value, handled, err := hapsScraper.Fields["title"](ctx); err != nil || !handled || value != test.wantTitle {
				t.Fatalf("title: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := hapsScraper.Fields["description"](ctx); err != nil || !handled || value != test.wantDescription {
				t.Fatalf("description: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := hapsScraper.Fields["image"](ctx); err != nil || !handled || value != test.wantImage {
				t.Fatalf("image: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := hapsScraper.Fields["category"](ctx); err != nil || !handled || !reflect.DeepEqual(value, test.wantCategory) {
				t.Fatalf("category: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := hapsScraper.Fields["ingredients"](ctx); err != nil || !handled || !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients: value=%#v handled=%v err=%v", value, handled, err)
			}
			value, handled, err := hapsScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			if len(steps) != test.wantStepCount {
				t.Fatalf("instructions count = %d, want %d", len(steps), test.wantStepCount)
			}
			if steps[0].Text != test.wantFirstStep {
				t.Fatalf("first step = %q", steps[0].Text)
			}
		})
	}
}
