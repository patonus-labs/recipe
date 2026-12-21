package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func przyslijPrzepisFixture(t *testing.T, name string) *Context {
	t.Helper()
	data, err := os.ReadFile("../../testdata/sites/przyslijprzepis.pl/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return testContext(t, string(data))
}

func TestPrzyslijPrzepisFields(t *testing.T) {
	tests := []struct {
		fixture         string
		wantIngredients []string
		wantStepCount   int
		wantTipCount    int
		wantFirstStep   string
	}{
		{
			fixture: "szarlotka.html",
			wantIngredients: []string{
				"3,5 szklanki mąki pszennej tortowej",
				"250 g zimnego masła lub margaryny",
				"5 łyżek cukru",
				"2,5 łyżeczki proszku do pieczenia",
				"5 żółtek",
				"3 łyżki śmietany kwaśnej 12 lub 18%",
				"5 białek + 1/2 szklanki cukru",
				"2,5 kg jabłek",
				"2 galaretki cytrynowe",
			},
			wantStepCount: 1,
			wantFirstStep: "Do miski dajemy składniki na ciasto-masło powinno być zimne i pokrojone na małe kawałeczki. Zagniatamy ciasto, dzielimy na dwie części. Jedną dajemy do woreczka i do zamrażarki a drugą wykładamy dno blaszki wyłożonej papierem do pieczenia. Wsadzamy do nagrzanego do 180 stopni piekarnika grzanie góra-dół bez termoobiegu i podpiekamy około 7 minut. Jabłka obieramy, trzemy na tarce o grubych oczkach, dajemy do garnka i prażymy ok 15 minut mieszając od czasu do czasu żeby się nie przypaliły. Do jabłek dodajemy 2 galaretki cytrynowe i dokładnie mieszamy. Wykładamy na podpieczone ciasto. Białka ubijamy na sztywną pianę, dodajemy stopniowo 0,5 szklanki cukru i miksujemy do uzyskania błyszczącej piany. Pianę wykładamy na jabłka. Na pianę trzemy ciasto, które było w zamrażarce. Szarlotkę wsadzamy do nagrzanego do 180 stopni piekarnika grzanie góra-dół bez termoobiegu i pieczemy o 40 minut na złoty kolor. Studzimy i wstawiamy do lodówki i gotowe.",
		},
		{
			fixture: "bigos.html",
			wantIngredients: []string{
				"2 kg dobrej kapusty kiszonej",
				"250 g karkówki",
				"250 g łopatki",
				"100 g boczku wędzonego",
				"2 kiełbasy śląskie",
				"3 grzybki suszone",
				"2 śliwki suszone",
				"2 cebule",
				"3 listki laurowe",
				"kilka ziaren ziela angielskiego i pieprzu",
				"smalec do smażenia cebuli i mięsa (ok. 100g)",
				"sól, pieprz, papryka ostra i słodka",
			},
			wantStepCount: 3,
			wantTipCount:  1,
			wantFirstStep: "Bigos z kiszonej kapusty: Kapustę opłukać, pokroić na mniejsze kawałki. Wrzucić kapustę do garnka,zalać wodą,aby przykryła kapustę. Zagotować i odlać wodę. Do kapusty wlać ok. 1 szklankę wody. Dodać ziele angielskie, pieprz, liście laurowe, grzybki i śliwki.",
		},
	}
	for _, test := range tests {
		t.Run(test.fixture, func(t *testing.T) {
			ctx := przyslijPrzepisFixture(t, test.fixture)

			value, handled, err := przyslijPrzepisScraper.Fields["ingredients"](ctx)
			if err != nil || !handled {
				t.Fatalf("ingredients: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients = %#v, want %#v", value, test.wantIngredients)
			}

			value, handled, err = przyslijPrzepisScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			stepCount, tipCount := 0, 0
			for _, step := range steps {
				if step.Kind == "tip" {
					tipCount++
				} else {
					stepCount++
				}
			}
			if stepCount != test.wantStepCount || tipCount != test.wantTipCount {
				t.Fatalf("steps/tips = %d/%d, want %d/%d", stepCount, tipCount, test.wantStepCount, test.wantTipCount)
			}
			if steps[0].Text != test.wantFirstStep {
				t.Fatalf("first step = %q", steps[0].Text)
			}
		})
	}
}
