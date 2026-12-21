package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func terazgotujeFixture(t *testing.T, name string) *Context {
	t.Helper()
	data, err := os.ReadFile("../../testdata/sites/terazgotuje.pl/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return testContext(t, string(data))
}

func TestTerazgotujeFields(t *testing.T) {
	tests := []struct {
		fixture         string
		wantTitle       string
		wantDescription string
		wantImage       string
		wantCategory    []string
		wantIngredients []string
		wantFirstStep   string
		wantLastStep    string
		wantStepCount   int
		wantTips        int
	}{
		{
			fixture:         "rogaliki.html",
			wantTitle:       "Babcia na święta zawsze robiła rogaliki na smalcu. Kruchutkie, pełne różanego nadzienia",
			wantDescription: "Przepis na rogaliki na smalcu z różanym nadzieniem. Dzięki zimnej śmietanie i odpowiedniemu zawijaniu konfitura pozostaje w środku.",
			wantImage:       "https://i.iplsc.com/-/000NNDAVIUNQRNYU-C461.jpg",
			wantCategory:    []string{"Przepisy"},
			wantIngredients: []string{
				"400 g mąki pszennej typu 450 lub 500",
				"200 g zimnego smalcu bez dodatków",
				"160–180 g gęstej, kwaśnej śmietany 18 proc.",
				"szczypta soli",
				"około 120–150 g gęstej marmolady lub konfitury różanej",
				"odrobina mąki do podsypania",
				"cukier puder do oprószenia.",
			},
			wantFirstStep: "Zagnieć ciasto. Wsyp mąkę i sól do miski, dodaj pokrojony smalec i rozetrzyj palcami, aż powstaną drobne grudki. Dodaj najpierw 160 g śmietany i krótko zagnieć. Jeśli ciasto nadal się rozsypuje i trudno zebrać je w kulę, dodaj po trochu pozostałą śmietanę.",
			wantStepCount: 5,
		},
		{
			fixture:         "sernik-pomaranczowy.html",
			wantTitle:       "Kremowy sernik pomarańczowy wprost rozpływa się w ustach. Koniecznie zrób na święta",
			wantDescription: "Kremowy sernik pomarańczowy to propozycja na bożonarodzeniowy deser. Przepis łączy masę twarogową z mascarpone oraz cytrusową glazurę.",
			wantImage:       "https://i.iplsc.com/-/000NN2IISMT7LE6N-C461.jpg",
			wantCategory:    []string{"Przepisy"},
			wantIngredients: []string{
				"180 gramów Herbatnik maślany",
				"70 gramów Masło",
				"1 szczypta Sól",
				"1000 gramów Twaróg sernikowy",
				"250 gramów Mascarpone",
				"5 sztuk Jajko",
				"180 gramów Cukier",
				"150 gramów Śmietana kwaśna 18%",
				"35 gramów Skrobia ziemniaczana",
				"70 mililitrów Sok pomarańczowy",
				"2 sztuki Skórka pomarańczowa",
				"1 łyżeczka Ekstrakt waniliowy",
				"1 szczypta Sól",
				"120 mililitrów Sok pomarańczowy",
				"1 sztuka Skórka pomarańczowa",
				"1 sztuka Jajko",
				"2 sztuki Żółtko",
				"65 gramów Cukier",
				"10 gramów Skrobia ziemniaczana",
				"40 gramów Masło",
				"1 sztuka Skórka pomarańczowa",
			},
			wantFirstStep: "Zacznij od przygotowania spodu. Herbatniki dokładnie rozdrobnij w malakserze lub włóż do woreczka i pokrusz za pomocą wałka. Masło roztop i połącz z pokruszonymi ciastkami oraz szczyptą soli. Dno tortownicy (u mnie o średnicy 24 cm) wyłóż papierem do pieczenia. Przełóż masę herbatnikową do formy i dokładnie dociśnij do dna, tworząc równą warstwę. Wstaw do piekarnika nagrzanego do 170°C i podpiekaj przez około 10 minut. Następnie wyjmij i pozostaw do wystudzenia. Zmniejsz temperaturę piekarnika do 150°C.",
			wantStepCount: 12,
			wantTips:      5,
		},
	}
	for _, test := range tests {
		t.Run(test.fixture, func(t *testing.T) {
			ctx := terazgotujeFixture(t, test.fixture)

			if value, handled, err := terazgotujeScraper.Fields["title"](ctx); err != nil || !handled || value != test.wantTitle {
				t.Fatalf("title: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := terazgotujeScraper.Fields["description"](ctx); err != nil || !handled || value != test.wantDescription {
				t.Fatalf("description: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := terazgotujeScraper.Fields["image"](ctx); err != nil || !handled || value != test.wantImage {
				t.Fatalf("image: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := terazgotujeScraper.Fields["category"](ctx); err != nil || !handled || !reflect.DeepEqual(value, test.wantCategory) {
				t.Fatalf("category: value=%#v handled=%v err=%v", value, handled, err)
			}
			if value, handled, err := terazgotujeScraper.Fields["ingredients"](ctx); err != nil || !handled || !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients: value=%#v handled=%v err=%v", value, handled, err)
			}
			value, handled, err := terazgotujeScraper.Fields["instructions"](ctx)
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
			if test.wantLastStep != "" && steps[len(steps)-1].Text != test.wantLastStep {
				t.Fatalf("last step = %q", steps[len(steps)-1].Text)
			}
			tips := 0
			for _, step := range steps {
				if step.Kind == "tip" {
					tips++
				}
			}
			if tips != test.wantTips {
				t.Fatalf("tips = %d, want %d", tips, test.wantTips)
			}
			if len(steps) > 0 && steps[0].Kind != "step" {
				t.Fatalf("first step kind = %q", steps[0].Kind)
			}
		})
	}
}
