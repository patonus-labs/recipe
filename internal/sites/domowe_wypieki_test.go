package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func loadDomoweWypiekiFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestDomoweWypiekiFieldsFixtures(t *testing.T) {
	tests := []struct {
		name            string
		html            string
		wantCategory    string
		wantIngredients []string
		wantStepCount   int
		wantFirstStep   string
		wantLastStep    string
	}{
		{
			name:         "szybki-piernik-bez-miksera.html",
			html:         "../../testdata/sites/domowe-wypieki.pl/szybki-piernik-bez-miksera.html",
			wantCategory: "Ciasta i torty",
			wantIngredients: []string{
				"350 g mąki pszennej",
				"200 g płynnego miodu",
				"120 g masła",
				"80 g cukru trzcinowego",
				"2 jajka (rozmiar M), temperatura pokojowa",
				"100 g kwaśnej śmietany 10- 18%, temperatura pokojowa",
				"60 g powideł śliwkowych, temperatura pokojowa",
				"10 g kakao",
				"1 płaska łyżeczka sody oczyszczonej",
				"20 g przyprawy do piernika*",
				"szczypta soli",
				"100 g czekolady gorzkiej (50- 60%)",
				"1 łyżeczka oleju rzepakowego lub słonecznikowego",
			},
			wantStepCount: 12,
			wantFirstStep: "Formę keksową o długości ok. 25 cm wyłożyć papierem do pieczenia. Odstawić na bok.",
			wantLastStep:  "Przygotować polewę czekoladową: Czekoladę połamać na kawałki i roztopić z łyżeczką oleju w kąpieli wodnej. Ciasto polać roztopioną czekoladą. (Można nią polać ostudzone po upieczeniu ciasto lub na drugi dzień, gdy piernik odpocznie).",
		},
		{
			name:         "monoporcje-ala-snickers.html",
			html:         "../../testdata/sites/domowe-wypieki.pl/monoporcje-ala-snickers.html",
			wantCategory: "Desery",
			wantIngredients: []string{
				"450 g serka kremowego typu Philadelphia, najlepiej schłodzonego",
				"25 g cukru pudru",
				"75 g masy krówkowej z puszki",
				"½ łyżki gładkiego masła orzechowego (100% orzechów w składzie)",
				"2 płaskie łyżeczki żelatyny w proszku (5 g)",
				"2 łyżki zimnej wody",
				"100 g słodkiej, płynnej śmietanki 30- 36%, schłodzonej",
				"ok. 70 g masy krówkowej z puszki, dobrze schłodzonej",
				"300 g czekolady mlecznej",
				"12 g oleju rzepakowego",
				"70 g solonych orzeszków ziemnych",
				"9 okrągłych, kruchych ciastek o średnicy ok. 7 cm (u mnie Digestive)",
				"silikonowe formy z półkulami o średnicy ok. 7 cm i pojemności ok. 80 ml każda",
			},
			wantStepCount: 14,
			wantFirstStep: "Przygotować masę serową: Żelatynę przełożyć do małego garnka, zalać 2 łyżkami zimnej wody, wymieszać i odstawić na 5-10 minut do napęcznienia.",
			wantLastStep:  "Przed podaniem warto wyjąć deserki z lodówki ok. 15- 20 minut wcześniej. Czekoladowa polewa lekko zmięknie, dzięki czemu deser będzie łatwiejszy do krojenia i przyjemniejszy w jedzeniu.",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testContext(t, loadDomoweWypiekiFixture(t, test.html))

			value, handled, err := domoweWypiekiScraper.Fields["category"](ctx)
			if err != nil || !handled {
				t.Fatalf("category: handled=%v err=%v", handled, err)
			}
			if value != test.wantCategory {
				t.Fatalf("category = %#v, want %q", value, test.wantCategory)
			}

			value, handled, err = domoweWypiekiScraper.Fields["ingredients"](ctx)
			if err != nil || !handled {
				t.Fatalf("ingredients: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients = %#v, want %#v", value, test.wantIngredients)
			}

			value, handled, err = domoweWypiekiScraper.Fields["instructions"](ctx)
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
				t.Fatalf("first step = %q, want %q", steps[0].Text, test.wantFirstStep)
			}
			if steps[len(steps)-1].Text != test.wantLastStep {
				t.Fatalf("last step = %q, want %q", steps[len(steps)-1].Text, test.wantLastStep)
			}
			for _, step := range steps {
				if step.Kind != "step" {
					t.Fatalf("step kind = %q for %q", step.Kind, step.Text)
				}
			}
		})
	}
}
