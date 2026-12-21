package sites

import (
	"os"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestSbsInstructionsFixtures(t *testing.T) {
	cases := []struct {
		fixture   string
		wantSteps int
		wantFirst string
		wantLast  string
	}{
		{
			fixture:   "../../testdata/sites/sbs.com.au/ratatouille.html",
			wantSteps: 4,
			wantFirst: "Heat a generous splash of oil in a frying pan over low heat and add the eggplant and one-third of the garlic. Season with salt and pepper and sauté until tender. Tip into a large bowl.",
			wantLast:  "Combine all the cooked vegetables in a pot. Add the tomatoes and juice and simmer gently for 1½ hours. Remove from the heat, taste for seasoning and stir in the basil.",
		},
		{
			fixture:   "../../testdata/sites/sbs.com.au/frying-pan-neapolitan-pizza.html",
			wantSteps: 6,
			wantFirst: "1. Mix the yeast and warm water in a bowl and stand for a few minutes or until foamy.",
			wantLast:  "6. Meanwhile, cut the dough into 2 (depending on how big you like your pizzas). Sprinkle one portion with semola and use your hands to stretch the dough into a disc, about 7-mm thick. In one fast movement, place the disc into the pan, spread a little tomato over the top, drizzle with oil and scatter with a few anchovies and capers. Cook for 2-3 minutes or until the bottom is golden and slightly scorched and the top is puffed but still pale. Add a few bocconcini, then place the pan into the oven, straight under the grill and cook for 3-5 minutes or until the cheese has melted and the top is golden and burnished. Using oven mitts, remove the pan from the oven, slide the pizza onto a board, top with basil and a little extra virgin olive oil and enjoy hot! Repeat with the remaining dough and toppings.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			html, err := os.ReadFile(tc.fixture)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(html))
			value, handled, err := sbsScraper.Fields["instructions"](ctx)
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
			if steps[0].Text != tc.wantFirst {
				t.Fatalf("first step = %q, want %q", steps[0].Text, tc.wantFirst)
			}
			if steps[len(steps)-1].Text != tc.wantLast {
				t.Fatalf("last step = %q, want %q", steps[len(steps)-1].Text, tc.wantLast)
			}
			for _, step := range steps {
				if step.Kind != "step" {
					t.Fatalf("step kind = %q for %q", step.Kind, step.Text)
				}
				if strings.Contains(step.Text, "Want more recipes like this") {
					t.Fatalf("noise leaked into step: %q", step.Text)
				}
			}
		})
	}
}
