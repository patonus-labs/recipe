package sites

import (
	"os"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestDeliciousAUInstructionsFixtures(t *testing.T) {
	cases := []struct {
		fixture       string
		wantSteps     int
		wantFirstName string
		wantFirstText string
	}{
		{
			fixture:       "../../testdata/sites/delicious.com.au/5-ingredient-choc-caramel-cake.html",
			wantSteps:     6,
			wantFirstName: "",
			wantFirstText: "Preheat oven to 160°C. Grease two 20cm baking pans and line with baking paper.",
		},
		{
			fixture:       "../../testdata/sites/delicious.com.au/20-minute-bolognese.html",
			wantSteps:     3,
			wantFirstName: "Step 1",
			wantFirstText: "Heat the oil in a large pan over high heat. Cook mince, stirring, for 3 minutes or until browned. Add tomato paste and garlic, and cook for 2 minutes, then add onion jam, soy sauce, lentils and 1 cup (250ml) water. Reduce heat to medium. Season with black pepper. Cook for 12 minutes or until slightly reduced. Remove from heat.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			html, err := os.ReadFile(tc.fixture)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(html))
			value, handled, err := deliciousAUScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			if len(steps) != tc.wantSteps {
				t.Fatalf("instructions count = %d, want %d", len(steps), tc.wantSteps)
			}
			if steps[0].Name != tc.wantFirstName {
				t.Fatalf("first step name = %q, want %q", steps[0].Name, tc.wantFirstName)
			}
			if steps[0].Text != tc.wantFirstText {
				t.Fatalf("first step text = %q, want %q", steps[0].Text, tc.wantFirstText)
			}
			for _, step := range steps {
				if step.Kind != "step" {
					t.Fatalf("step kind = %q for %q", step.Kind, step.Text)
				}
			}
		})
	}
}
