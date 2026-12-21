package sites

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestPortalKucharskiFixtures(t *testing.T) {
	tests := []struct {
		name            string
		path            string
		url             string
		wantTitle       string
		wantDescription string
		wantImage       string
		wantIngredients []string
		wantStepPrefix  string
		wantStepSuffix  string
		wantCategories  []string
	}{
		{
			name:            "tarta-szpinakowa.html",
			path:            "../../testdata/sites/portalkucharski.pl/tarta-szpinakowa.html",
			url:             "https://portalkucharski.pl/przepisy/szczegoly/4116/tarta-szpinakowa",
			wantTitle:       "Tarta szpinakowa",
			wantDescription: "Smaczna",
			wantImage:       "https://portalkucharski.pl/img/default_recipes/8.jpg",
			wantIngredients: []string{
				"ser żółty 10 dag",
				"szpinak 50 dag",
				"mąka 25 dag",
				"masło 10 dag",
				"jajka 5 szt.",
				"Śmietana 18% 250 ml",
				"cebula 2 szt.",
				"czosnek 1 łyżk.",
				"sól kuchenna 1 łyżecz.",
				"mielony pieprz 1 łyżecz.",
				"gałka muszkatołowa 1 szt.",
			},
			wantStepPrefix: "Spód:zagnieśc ciasto z mąki,masła,1 zółtka,2 łyżek śmietany, szczypty soli.",
			wantStepSuffix: "Wylac na podpieczone ciasto i razem piec ok 35 min. w 180 stopniach.",
			wantCategories: []string{"Warzywa i dodatki"},
		},
		{
			name:            "szczegoly-1029.html",
			path:            "../../testdata/sites/portalkucharski.pl/szczegoly-1029.html",
			url:             "https://portalkucharski.pl/przepisy/szczegoly/1029",
			wantTitle:       "Zupa jarzynowa dietetyczna",
			wantDescription: "Po zagotowaniu z zupy dodać zieleninę",
			wantImage:       "https://portalkucharski.pl/img/default_recipes/1.jpg",
			wantIngredients: []string{
				"włoszczyzna 15 dag",
				"kalafior 30 dag",
				"marchew 10 dag",
				"fasola szparagowa 20 dag",
				"ziemniak 30 dag",
				"masło 4 dag",
				"mąka 2 dag",
				"sól 1 szczypta",
				"koper 1 łyżk.",
			},
			wantStepPrefix: "Włoszczyznę i kości opłukać, oczyścić, ugotować wywar.",
			wantStepSuffix: "Po zagotowaniu z zupą dodać zieleninę, do podprawy zastosować tylko surowe masło (bez mąki).",
			wantCategories: []string{"Zupy"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := os.ReadFile(test.path)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(data))
			ctx.URL = test.url

			checkStringField := func(field, want string) {
				t.Helper()
				value, handled, fieldErr := portalKucharskiScraper.Fields[field](ctx)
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

			value, handled, err := portalKucharskiScraper.Fields["ingredients"](ctx)
			if err != nil || !handled || !reflect.DeepEqual(value, test.wantIngredients) {
				t.Fatalf("ingredients = %#v handled=%v err=%v, want %#v", value, handled, err, test.wantIngredients)
			}

			value, handled, err = portalKucharskiScraper.Fields["category"](ctx)
			if err != nil || !handled || !reflect.DeepEqual(value, test.wantCategories) {
				t.Fatalf("category = %#v handled=%v err=%v, want %#v", value, handled, err, test.wantCategories)
			}

			value, handled, err = portalKucharskiScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			if len(steps) != 1 {
				t.Fatalf("step count = %d, want 1", len(steps))
			}
			if !strings.HasPrefix(steps[0].Text, test.wantStepPrefix) {
				t.Fatalf("step prefix mismatch: %q", steps[0].Text)
			}
			if !strings.HasSuffix(steps[0].Text, test.wantStepSuffix) {
				t.Fatalf("step suffix mismatch: %q", steps[0].Text)
			}
			if strings.Contains(strings.ToLower(steps[0].Text), "smacznego") {
				t.Fatalf("sign-off leaked into step: %q", steps[0].Text)
			}
			if steps[0].Kind != "step" {
				t.Fatalf("step kind = %q", steps[0].Kind)
			}
		})
	}
}

func TestPortalKucharskiResolveURL(t *testing.T) {
	if got := portalKucharskiResolveURL("https://portalkucharski.pl/przepisy/szczegoly/1", "/img/a.jpg"); got != "https://portalkucharski.pl/img/a.jpg" {
		t.Fatalf("resolve = %q", got)
	}
}
