package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func loadWielkieZarcieFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../testdata/sites/wielkiezarcie.com/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestWielkieZarcieFieldsFixtures(t *testing.T) {
	tests := []struct {
		name            string
		html            string
		wantDescription string
		wantCategories  []string
		wantIngredients []string
		wantSteps       []string
	}{
		{
			name:            "kluski-leniwe.html",
			html:            "kluski-leniwe.html",
			wantDescription: "Wszystkie składniki łączymy a następnie formujemy wałeczki i kroimy na małe kawałki. Gotujemy w osolonej wodzie aż kluski wypłyną na wierzch, przed podaniem posypujemy cukrem",
			wantCategories:  []string{"Potrawy mączne", "Kluski, pyzy, kopytka"},
			wantIngredients: []string{
				"250 g sera białego śmietankowego w kostce",
				"jajko",
				"szczypta soli",
				"1/2 szklanki mąki",
				"cukier trzcinowy do posypania",
			},
			wantSteps: []string{
				"Wszystkie składniki łączymy a następnie formujemy wałeczki i kroimy na małe kawałki. Gotujemy w osolonej wodzie aż kluski wypłyną na wierzch, przed podaniem posypujemy cukrem trzcinowym",
			},
		},
		{
			name:            "biszkopt.html",
			html:            "biszkopt.html",
			wantDescription: "Ubić pianę z białek, dodać cukier (można nieco zmniejszyć jego ilość) i dobrze rozmiksować. Masa białkowo-cukrowa powinna być lśniąca i sztywna.Żółta, ocet i proszek",
			wantCategories:  []string{"Ciasta", "Ciasta biszkoptowe"},
			wantIngredients: []string{
				"6 jaj",
				"1 szkl mąki ziemniaczanej",
				"1/2 szkl. mąki pszennej ( lub 1 i 1/2 szkl. mąki pszennej)",
				"1 łyżeczka proszku do pieczenia",
				"1 i 1/2 szkl. cukru",
				"łyżka stołowa octu",
			},
			wantSteps: []string{
				"Ubić pianę z białek, dodać cukier (można nieco zmniejszyć jego ilość) i dobrze rozmiksować. Masa białkowo-cukrowa powinna być lśniąca i sztywna.",
				"Żółta, ocet i proszek do pieczenia wymieszać w innej miseczce (zamiast octu może być sok z 1/2 cytryny, ważny jest kwas, który zetnie białka) i dodać do ubitej przedtem piany.",
				"Na koniec do masy wsypać przesianą mąkę i bardzo delikatnie wymieszać.",
				"Piec ok 30 - 40 min w temp. ok 170-180 stopni (przy zastosowaniu funkcji termoobiegu w nieco niższej temperaturze).",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testContext(t, loadWielkieZarcieFixture(t, test.html))

			value, handled, err := wielkieZarcieScraper.Fields["description"](ctx)
			if err != nil || !handled {
				t.Fatalf("description: handled=%v err=%v", handled, err)
			}
			if value != test.wantDescription {
				t.Fatalf("description = %#v, want %#v", value, test.wantDescription)
			}

			value, handled, err = wielkieZarcieScraper.Fields["category"](ctx)
			if err != nil || !handled {
				t.Fatalf("category: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantCategories) {
				t.Fatalf("category = %#v, want %#v", value, test.wantCategories)
			}

			value, handled, err = wielkieZarcieScraper.Fields["ingredients"](ctx)
			if err != nil || !handled {
				t.Fatalf("ingredients: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients = %#v, want %#v", value, test.wantIngredients)
			}

			value, handled, err = wielkieZarcieScraper.Fields["instructions"](ctx)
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
