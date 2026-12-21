package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestPychotkaFixtures(t *testing.T) {
	tests := []struct {
		name            string
		path            string
		wantTitle       string
		wantDescription string
		wantImage       string
		wantIngredients []string
		wantStepCount   int
		wantFirstStep   string
		wantLastStep    string
		wantCategories  []string
	}{
		{
			name:            "rabarbarowe-ciasto.html",
			path:            "../../testdata/sites/pychotka.pl/rabarbarowe-ciasto.html",
			wantTitle:       "Rabarbarowe ciasto",
			wantDescription: "Najlepsze przepisy na domowe wypieki. Tym razem przepis na rabarbarowe ciasto. Przepis zawiera: rabarbar, jogurt, mąkę i jajka.",
			wantImage:       "https://pychotka.pl/wp-content/uploads/2020/06/foto_rabarbarowe-ciasto.jpg",
			wantIngredients: []string{
				"500 g rabarbaru",
				"¾ szkl oleju",
				"1 kubeczek jogurtu naturalnego",
				"450 g mąki pszennej",
				"100 g cukru",
				"16 g cukru waniliowego",
				"3 jajka",
				"1,5 łyżeczki proszku do pieczenia",
			},
			wantStepCount:  10,
			wantFirstStep:  "Do dużej miski przesiać mąkę z dodatkiem proszku do pieczenia.",
			wantLastStep:   "Wstawić do piekarnika rozgrzanego do 180 stopni i piec około 50 minut.",
			wantCategories: []string{"Ciasta"},
		},
		{
			name:            "ogorkowy-chlodnik-na-upalne-dni-hani.html",
			path:            "../../testdata/sites/pychotka.pl/ogorkowy-chlodnik-na-upalne-dni-hani.html",
			wantTitle:       "Ogórkowy chłodnik na upalne dni Hani",
			wantDescription: "Na dworze coraz cieplej, więc na obiad idealnie sprawdzą się chłodniki. Tym razem przepis na ogórkowy chłodnik. Do jego wykonania potrzebujesz: ogórków gruntowych, kefiru, jogurtu, koperku.",
			wantImage:       "https://pychotka.pl/wp-content/uploads/2020/06/foto_ogorkowy-chlodnik-na-upalne-dni.jpg",
			wantIngredients: []string{
				"8 ogórków gruntowych",
				"1 szkl jogurtu naturalnego",
				"1 szkl kefiru",
				"1 ząbek czosnku",
				"½ pęczka koperku",
				"½ pęczka szczypiorku",
				"1 łyżeczka soku z cytryny",
				"sól",
				"pieprz",
			},
			wantStepCount:  9,
			wantFirstStep:  "Ogórki dokładnie umyć i zetrzeć na tarce o dużych oczkach.",
			wantLastStep:   "Na koniec można udekorować plasterkami ogórka.",
			wantCategories: []string{"Chłodniki"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := os.ReadFile(test.path)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(data))

			checkStringField := func(field, want string) {
				t.Helper()
				value, handled, fieldErr := pychotkaScraper.Fields[field](ctx)
				if fieldErr != nil || !handled {
					t.Fatalf("%s: handled=%v err=%v", field, handled, fieldErr)
				}
				if value != want {
					t.Fatalf("%s = %#v, want %q", field, value, want)
				}
			}
			checkStringField("title", test.wantTitle)
			checkStringField("description", test.wantDescription)
			checkStringField("image", test.wantImage)

			value, handled, err := pychotkaScraper.Fields["ingredients"](ctx)
			if err != nil || !handled || !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients = %#v handled=%v err=%v, want %#v", value, handled, err, test.wantIngredients)
			}

			value, handled, err = pychotkaScraper.Fields["category"](ctx)
			if err != nil || !handled || !reflect.DeepEqual(value, test.wantCategories) {
				t.Fatalf("category = %#v handled=%v err=%v, want %#v", value, handled, err, test.wantCategories)
			}

			value, handled, err = pychotkaScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			if len(steps) != test.wantStepCount {
				t.Fatalf("step count = %d, want %d", len(steps), test.wantStepCount)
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
