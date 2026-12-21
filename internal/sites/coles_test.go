package sites

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestColesFieldsFixtures(t *testing.T) {
	cases := []struct {
		fixture         string
		wantTitle       string
		wantDesc        string
		wantImage       string
		wantIngredients []string
		wantSteps       int
		wantFirstStep   string
	}{
		{
			fixture:   "../../testdata/sites/coles.com.au/10-minute-salmon-salad.html",
			wantTitle: "10-minute salmon salad",
			wantDesc:  "In just 10 minutes you can whip up this tasty salmon salad. It's perfect for when you're in a rush.",
			wantImage: "https://www.coles.com.au/content/dam/coles/inspire-create/august21-images/August21-10-minute-salmon-salad-976x549.jpg",
			wantIngredients: []string{
				"350g Coles Kitchen Green Goddess Salad Kit",
				"310g jar Always Fresh Roasted Pepper Strips (capsicum) , drained",
				"200g Perino tomatoes, halved",
				"420g can Coles Chick Peas, rinsed, drained",
				"415g can Coles Premium Wild Caught Pink Salmon, drained, flaked",
			},
			wantSteps:     3,
			wantFirstStep: "Heat a small frying pan over medium heat. Add the almonds from the salad kit and cook, stirring, for 1-2 mins or until golden. Transfer to a plate and set aside to cool.",
		},
		{
			fixture:   "../../testdata/sites/coles.com.au/5-ingredient-sausage-rolls.html",
			wantTitle: "5-ingredient sausage rolls",
			wantDesc:  "Homemade sausage rolls have never been easier. 5 ingredients, a few easy steps and voila - golden perfection!",
			wantImage: "https://www.coles.com.au/content/dam/coles/inspire-create/aug20-images/August20_5-Ingredient-Sausage-Rolls-976X549.jpg",
			wantIngredients: []string{
				"1 brown onion, coarsely grated",
				"2 tsp fennel seeds",
				"500g pkt Coles Garlic & Herb Pork Sausages, casings removed",
				"1 1/2 sheets frozen puff pastry, thawed",
				"1 Coles Australian Free Range Egg, lightly whisked",
			},
			wantSteps:     3,
			wantFirstStep: "Preheat oven to 200°C. Line a baking tray with baking paper. Heat a non-stick frying pan over medium heat. Add the onion and half the fennel seeds. Cook, stirring, for 5 mins or until the onion softens. Cool slightly. Transfer to a bowl with the sausage. Use your hands to mix until combined. Divide into 3 portions.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			html, err := os.ReadFile(tc.fixture)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(html))
			check := func(field string, want any) {
				t.Helper()
				value, handled, fieldErr := colesScraper.Fields[field](ctx)
				if fieldErr != nil || !handled {
					t.Fatalf("%s: handled=%v err=%v", field, handled, fieldErr)
				}
				if !reflect.DeepEqual(value, want) {
					t.Fatalf("%s = %#v, want %#v", field, value, want)
				}
			}
			check("title", tc.wantTitle)
			check("description", tc.wantDesc)
			check("image", tc.wantImage)
			check("ingredients", tc.wantIngredients)
			check("category", []string{})

			value, handled, err := colesScraper.Fields["instructions"](ctx)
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
			if steps[0].Text != tc.wantFirstStep {
				t.Fatalf("first step = %q, want %q", steps[0].Text, tc.wantFirstStep)
			}
			for _, step := range steps {
				if step.Kind != "step" {
					t.Fatalf("step kind = %q for %q", step.Kind, step.Text)
				}
				if strings.Contains(step.Text, "Step 1") {
					t.Fatalf("step heading leaked into text: %q", step.Text)
				}
			}
		})
	}
}
