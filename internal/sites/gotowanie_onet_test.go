package sites

import (
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func loadGotowanieOnetFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile("../../testdata/sites/gotowanie.onet.pl/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestGotowanieOnetFieldsFixtures(t *testing.T) {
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
			name:            "ciasto-cytrynowe.html",
			html:            "ciasto-cytrynowe.html",
			wantTitle:       "Szybkie ciasto cytrynowe - wilgotne, maślane i bardzo aromatyczne",
			wantDescription: `Ciasto cytrynowe to prawdziwy fenomen, któremu z radością się poddajemy. Jest niezwykle aromatyczne i orzeźwiające, a przy tym również bardzo maślane i wilgotne. W połączeniu ze słodkim lukrem, tworzy fantastyczną kombinację, która z pewnością podbije wasze kubki smakowe. Co więcej, nasz przepis na ciasto cytrynowe jest tak prosty, że z jego przygotowaniem poradzą sobie nawet osoby bez jakiegokolwiek doświadczenia w pieczeniu. Jeśli zatem masz ochotę na smaczne i łatwe ciasto - właśnie je znalazłeś!`,
			wantImage:       "https://ocdn.eu/pulscms-transforms/1/OXak9kpTURBXy8wYThiZjcxNWNlZGUyMWY5NzQ1YWI5Y2MwN2YwZGU0OC5qcGeTlQMAzQEizRVgzQwHkwmmNzZiN2Q5BpMFzQSwzQJ23gABoTAB/ciasto-cytrynowe.jpg",
			wantCategories:  []string{"Ciasta", "Ciasta wielkanocne"},
			wantIngredients: []string{
				"125 g masła",
				"150 g mąki pszennej",
				"125 g cukru",
				"4 jajka",
				"łyżeczka proszku do pieczenia",
				"2 łyżki soku z cytryny",
				"skórka starta z 2 cytryn",
			},
			wantSteps: []string{
				"1. Rozbijamy jajka i oddzielamy białka od żółtek.",
				"2. Do białek dodajemy szczyptę soli i ubijamy je na sztywną pianę. Następnie wkładamy je do lodówki.",
				"3. Mieszamy mąkę z proszkiem do pieczenia i przesiewamy do osobnego naczynia.",
				"4. Miękkie masło umieszczamy w dużej misce, dodajemy do niego cukier i ucieramy mikserem na gładką masę.",
				"5. Cały czas miksując, dodajemy do masy po jednym żółtku.",
				"6. Cytryny należy dokładnie umyć i sparzyć we wrzątku, a następnie otrzeć z nich skórkę i wycisnąć sok.",
				"7. Skórkę z cytryny i sok dodajemy do masy i ponownie miksujemy całość.",
				"8. Do masy dodajemy mąkę z proszkiem do pieczenie w trzech partiach, za każdym razem dokładnie miksując wszystkie składniki.",
				"9. Kiedy masa jest gładka i jednolita, dodajemy do niej pianę z białek i bardzo delikatnie mieszamy przy pomocy szpatułki lub drewnianej łyżki.",
				"10. Formę keksową smarujemy masłem i oprószamy delikatnie mąką, po czym przekładamy do niej masę cytrynową.",
				"11. Wkładamy do piekarnika nagrzanego do 170 stopni Celsjusza i pieczemy ok. 45 minut.",
				"12. Po około 40 minutach warto sprawdzić, czy ciasto jest już gotowe (przy pomocy patyczka).",
				"13. Po wyjęciu ciasta z piekarnika, odstawiamy je na 15 minut, następnie wyjmujemy z formy i kładziemy na kratce. Gdy nasze ciasto cytrynowe całkowicie wystygnie, możemy je udekorować cukrem pudrem lub polać lukrem cytrynowym.",
			},
		},
		{
			name:            "sernik-na-zimno.html",
			html:            "sernik-na-zimno.html",
			wantTitle:       "Sernik na zimno z twarogu bez pieczenia. Jeden dodatek odmienia ciasto, to będzie hit",
			wantDescription: `Czy sernik na zimno z twarogu to dobre ciasto na święta? Oczywiście, że tak! Jest pyszne, wygląda jak z cukierni i stanowi miłą odmianę przy wszystkich cięższych ciastach z makiem. Warto wykończyć go frużeliną owocową, wtedy każdy będzie prosił o dokładkę. Jak zrobić sernik bez pieczenia?`,
			wantImage:       "https://ocdn.eu/pulscms-transforms/1/Oozk9kpTURBXy8yODBlMDllYzM0MTE1NGJlYzE5ZDNkZjIxY2UwNTM3Ny5qcGeTlQMAzJnNEyDNCsKTCaZmMzBhN2MGkwXNBLDNAnbeAAGhMAE/sernik-bez-pieczenia-to-pyszny-i-latwy-do-przygotowania-przysmak-na-swieta.jpg",
			wantCategories:  []string{"ciasto", "Desery", "sernik", "Ciasta"},
			wantIngredients: []string{
				"0,5 kg twarogu w kostce lub z wiaderka,",
				"0,25 dag cukru,",
				"5 dag masła,",
				"5 żółtek,",
				"0,5 szklanki mleka",
				"1 opakowanie cukru wanilinowego",
				"2 łyżeczki żelatyny lub 1 galaretka owocowa rozpuszczona w mniejszej niż sugerowana na opakowaniu ilości wody,",
				"2-3 opakowania galaretki owocowej, najlepiej truskawkowej lub frużelina owocowa/masa kajmakowa",
				`duża paczka biszkoptów — "kocich języczków" lub okrągłych.`,
			},
			wantSteps: []string{
				"Jeśli korzystamy z niezmielonego twarogu (np. w kostce) mielimy go trzykrotnie w specjalnej maszynce lub dokładnie przecieramy przez sito.",
				"Przygotowujemy owoce: umyte i osuszone truskawki kroimy na połówki i odkładamy. Jeśli owoce są duże, wykorzystujemy trzy opakowania galaretki, jeśli mniejsze, dwa wystarczą, by przykryć ich warstwę. Te rozpuszczamy w mniejszej ilości wody (350-400 ml na opakowanie) i odstawiamy w chłodne miejsce, by galaretka zgęstniała, ale nie stężała.",
				"Żółtka ucieramy z cukrem oraz cukrem wanilinowym, dodajemy je do twarogu, cały czas mieszając — możemy użyć do tego miksera na wolnych obrotach.",
				"Roztapiamy masło i dodajemy je do masy twarogowej, mieszamy.",
				"Żelatynę zalewamy niewielką ilością zimnej wody — tak, by się w niej wstępnie rozpuściła, następnie dolewamy gorące mleko. Całość mieszamy, dodajemy do masy twarogowej.",
				"Okrągłą tortownicę lub silikonową albo metalową formę do ciasta wykładamy możliwie równo i dokładnie biszkoptami. Zwilżamy je odrobinę wodą, by pozostały na miejscu, gdy zalejemy je masą twarogową.",
				"Zalewamy biszkopty masą twarogową. Wstawiamy do lodówki. Gdy masa się zetnie, smarujemy frużeliną lub masą kajmakową, układamy ulubione owoce lub wylewamy galaretkę i ponownie wstawiamy do lodówki. Smacznego!",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := testContext(t, loadGotowanieOnetFixture(t, test.html))

			value, handled, err := gotowanieOnetScraper.Fields["title"](ctx)
			if err != nil || !handled {
				t.Fatalf("title: handled=%v err=%v", handled, err)
			}
			if value != test.wantTitle {
				t.Fatalf("title = %#v, want %#v", value, test.wantTitle)
			}

			value, handled, err = gotowanieOnetScraper.Fields["description"](ctx)
			if err != nil || !handled {
				t.Fatalf("description: handled=%v err=%v", handled, err)
			}
			if value != test.wantDescription {
				t.Fatalf("description = %#v, want %#v", value, test.wantDescription)
			}

			value, handled, err = gotowanieOnetScraper.Fields["image"](ctx)
			if err != nil || !handled {
				t.Fatalf("image: handled=%v err=%v", handled, err)
			}
			if value != test.wantImage {
				t.Fatalf("image = %#v, want %#v", value, test.wantImage)
			}

			value, handled, err = gotowanieOnetScraper.Fields["category"](ctx)
			if err != nil || !handled {
				t.Fatalf("category: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantCategories) {
				t.Fatalf("category = %#v, want %#v", value, test.wantCategories)
			}

			value, handled, err = gotowanieOnetScraper.Fields["ingredients"](ctx)
			if err != nil || !handled {
				t.Fatalf("ingredients: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients = %#v, want %#v", value, test.wantIngredients)
			}

			value, handled, err = gotowanieOnetScraper.Fields["instructions"](ctx)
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
