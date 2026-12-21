package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func loadKuchniaWpFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../testdata/sites/kuchnia.wp.pl/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestKuchniaWpFieldsFixtures(t *testing.T) {
	tests := []struct {
		name            string
		html            string
		wantTitle       string
		wantDescription string
		wantImage       string
		wantCategories  []string
		wantIngredients []string
		wantSteps       []string
	}{
		{
			name:            "kapusta-z-grochem.html",
			html:            "kapusta-z-grochem.html",
			wantTitle:       "To dawny duet wigilijny. Ten przepis wraca na świąteczne stoły",
			wantDescription: `Zanim na wigilijnych stołach na dobre rozgościły się uszka, karp i sałatka jarzynowa, w wielu domach pojawiała się kapusta z grochem. Proste składniki, żadnych drogich dodatków, a mimo to danie było konkretne...`,
			wantImage:       "https://v.wpimg.pl/NjI0NWY0YQsoUjhkdktsHmsKbD4wEmJIPBJ0dXYBfFp5SHZnaR8oAyVVPDIpX2ANO0U-Ni5AYBolHy8nMB84W2ZUJyQpXC8TZlUjNTxUYQ57AXw2agAsRyxUL2d0BH4Pex12bz0GYwssVHhlbQUoXigFKHUk",
			wantCategories:  []string{"Okazje", "Boże Narodzenie"},
			wantIngredients: []string{
				"500 g kiszonej kapusty,",
				"250 g grochu łuskanego w połówkach,",
				"2 cebule,",
				"30 g suszonych grzybów (opcjonalnie),",
				"3 łyżki oleju rzepakowego,",
				"2 liście laurowe,",
				"4 ziarna ziela angielskiego,",
				"1/2 łyżeczki majeranku,",
				"1/2 łyżeczki pieprzu czarnego,",
				"1/2 łyżeczki soli.",
			},
			wantSteps: []string{
				"Przepłucz groch na sitku, zalej go zimną wodą i odstaw na noc.",
				"Przełóż suszone grzyby do miseczki, zalej je gorącą wodą i odstaw na około 30 minut.",
				"Odcedź groch, przełóż go do garnka, zalej świeżą wodą i gotuj przez około 35–40 minut, aż będzie miękki.",
				"Odsącz grzyby, zachowaj wodę z moczenia i pokrój je w drobne kawałki.",
				"Jeśli kapusta jest bardzo kwaśna, szybko opłucz ją pod zimną wodą. Posiekaj ją, przełóż do drugiego garnka, dodaj grzyby, liście laurowe, ziele angielskie i wodę z moczenia grzybów.",
				"Duś kapustę pod przykryciem przez około 30 minut, aż zmięknie.",
				"Obierz cebule, pokrój je w drobną kostkę i podsmaż na oleju, aż się zezłocą.",
				"Dodaj do kapusty ugotowany groch, podsmażoną cebulę, majeranek, pieprz i sól.",
				"Gotuj całość jeszcze przez 10 minut na małym ogniu, często mieszając. Gotowe!",
			},
		},
		{
			name:            "ciasto-kokosowe.html",
			html:            "ciasto-kokosowe.html",
			wantTitle:       "Ciasto Kokosowe",
			wantDescription: "",
			wantImage:       "https://v.wpimg.pl/emVwaXMuSgw3FRdrYg5HGXRNQzEkV0lPI1VbemJDUVkuQ1BoYh4QDj4ZCDljAhUOMhlPKCFaHzImBRs9PRwWQyYZBnow",
			wantCategories:  []string{"Przepisy"},
			wantIngredients: []string{
				"Ciasto:",
				"1.5 szklanki cukru",
				"1 margaryna",
				"6 łyżek wody",
				"cukier waniliowy",
				"3 łyżki kakao",
				"1.5 szklanki mąki",
				"3 jajka",
				"3 płaskie łyżeczki proszku do pieczenia",
				"Polewa:",
				"0.5 litra mleka",
				"3/4 szklanki cukru",
				"1 cukier waniliowy",
				"25 dag wiórek kokosowych",
				"1 margaryna",
				"2 łyżki kaszy mannej",
			},
			wantSteps: []string{
				"Ciasto: Wymieszać cukier, margarynę, wodę, cukier waniliowy oraz kakao. Po wymieszaniu zagotować i ostudzić. Odlać jedną szklankę na polewę. Do reszty dodać mąkę, jajka oraz proszek do pieczenia. Po upieczeniu przekroić.",
				"Polewa: Mleko gotować z cukrem i cukrem waniliowym. Następnie dodać kaszę manną i kokos oraz po kawałku margaryny.",
				"Gorącą masą przełożyć ciasto. Polać polewą, a następnie posypać wiórkami kokosowymi.",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testContext(t, loadKuchniaWpFixture(t, test.html))

			value, handled, err := kuchniaWpScraper.Fields["title"](ctx)
			if err != nil || !handled {
				t.Fatalf("title: handled=%v err=%v", handled, err)
			}
			if value != test.wantTitle {
				t.Fatalf("title = %#v, want %#v", value, test.wantTitle)
			}

			value, handled, err = kuchniaWpScraper.Fields["description"](ctx)
			if err != nil || !handled {
				t.Fatalf("description: handled=%v err=%v", handled, err)
			}
			if value != test.wantDescription {
				t.Fatalf("description = %#v, want %#v", value, test.wantDescription)
			}

			value, handled, err = kuchniaWpScraper.Fields["image"](ctx)
			if err != nil || !handled {
				t.Fatalf("image: handled=%v err=%v", handled, err)
			}
			if value != test.wantImage {
				t.Fatalf("image = %#v, want %#v", value, test.wantImage)
			}

			value, handled, err = kuchniaWpScraper.Fields["category"](ctx)
			if err != nil || !handled {
				t.Fatalf("category: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantCategories) {
				t.Fatalf("category = %#v, want %#v", value, test.wantCategories)
			}

			value, handled, err = kuchniaWpScraper.Fields["ingredients"](ctx)
			if err != nil || !handled {
				t.Fatalf("ingredients: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients = %#v, want %#v", value, test.wantIngredients)
			}

			value, handled, err = kuchniaWpScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			if len(steps) != len(test.wantSteps) {
				t.Fatalf("instructions count = %d, want %d", len(steps), len(test.wantSteps))
			}
			for i, step := range steps {
				if step.Text != test.wantSteps[i] {
					t.Fatalf("step %d = %q, want %q", i, step.Text, test.wantSteps[i])
				}
				if step.Kind != "step" {
					t.Fatalf("step %d kind = %q", i, step.Kind)
				}
				if step.Name != "" || step.ImageURL != "" {
					t.Fatalf("step %d has unexpected name/image: %+v", i, step)
				}
			}
		})
	}
}
