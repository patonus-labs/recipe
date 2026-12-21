package sites

import (
	"os"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestMniamMniamInstructionsFixtures(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		wantCount int
		wantFirst string
		wantLast  string
		notStep   string
	}{
		{
			name:      "air fryer mushrooms",
			path:      "../../testdata/sites/mniammniam.com/chrupiace-pieczarki-faszerowane-z-air-fryera.html",
			wantCount: 8,
			wantFirst: "Pieczarki umyj i usuń ogonki.",
			wantLast:  "Podawaj gorące, najlepiej od razu po upieczeniu.",
			notStep:   "Air fryer świetnie nadaje się",
		},
		{
			name:      "one pan orzo",
			path:      "../../testdata/sites/mniammniam.com/makaron-z-kurczakiem-i-pieczarkami-z-jednej-patelni.html",
			wantCount: 6,
			wantFirst: "Przygotuj składniki. Kurczaka pokrój w większe kawałki i dopraw: sól oszczędnie, pieprz śmiało. Cebulę posiekaj w drobną kostkę, marchew pokrój w małą kostkę. Pieczarki: małe przekrój na połówki, większe na ćwiartki.",
			wantLast:  "Daj mu „dojść”. Zdejmij z ognia, przykryj na 2–3 minuty, żeby makaron wchłonął ostatnie krople sosu. Podawaj prosto z patelni.",
			notStep:   "kwintesencja",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := os.ReadFile(test.path)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(data))
			value, handled, err := mniamMniamScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			if len(steps) != test.wantCount {
				t.Fatalf("step count = %d, want %d", len(steps), test.wantCount)
			}
			if steps[0].Text != test.wantFirst {
				t.Fatalf("first step = %q, want %q", steps[0].Text, test.wantFirst)
			}
			if steps[len(steps)-1].Text != test.wantLast {
				t.Fatalf("last step = %q, want %q", steps[len(steps)-1].Text, test.wantLast)
			}
			for _, step := range steps {
				if step.Kind != "step" {
					t.Fatalf("step kind = %q for %q", step.Kind, step.Text)
				}
				if strings.Contains(step.Text, test.notStep) {
					t.Fatalf("article prose leaked into steps: %q", step.Text)
				}
			}
		})
	}
}
