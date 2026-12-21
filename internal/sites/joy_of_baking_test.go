package sites

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func joyOfBakingFixture(t *testing.T, path, pageURL string) *Context {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := testContext(t, string(data))
	ctx.URL = pageURL
	return ctx
}

func joyOfBakingField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	value, handled, err := joyOfBakingScraper.Fields[field](ctx)
	if err != nil || !handled {
		t.Fatalf("%s: handled=%v err=%v", field, handled, err)
	}
	return value
}

func TestJoyOfBakingFixtureFields(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		url         string
		title       string
		description string
		image       string
		ingredients []string
		steps       int
		firstStep   string
		lastStep    string
		lastKind    string
	}{
		{
			name:        "chocolate chip cookies",
			path:        "../../testdata/sites/joyofbaking.com/chocolate-chip-cookies.html",
			url:         "https://www.joyofbaking.com/ChocolateChipCookies.html",
			title:       "Chocolate Chip Cookies",
			description: "Chocolate Chip Cookies are made with butter and a combination of white and brown sugars which produces a rich and chewy cookie.",
			image:       "https://www.joyofbaking.com/images/chocolatechipcookies.jpg",
			ingredients: []string{
				"1 cup (225 grams) unsalted butter, at room temperature",
				"3/4 cup (150 grams) granulated white sugar",
				"3/4 cup (160 grams) light brown sugar (firmly packed)",
				"2 large (100 grams) eggs, at room temperature",
				"1 1/2 teaspoons (6 grams) pure vanilla extract",
				"2 1/4 cups (295 grams) all-purpose flour",
				"1 teaspoon (4 grams) baking soda",
				"1/2 teaspoon (2 grams) salt",
				"1 1/2 cups (270 grams) semisweet or bittersweet chocolate chips",
				"Chocolate Chunks or Chips",
			},
			steps:     5,
			firstStep: "Preheat your oven to 375 degrees F",
			lastStep:  "Note: You can freeze this dough.",
			lastKind:  "tip",
		},
		{
			name:        "pancakes",
			path:        "../../testdata/sites/joyofbaking.com/pancakes.html",
			url:         "https://www.joyofbaking.com/breakfast/Pancakes.html",
			title:       "Pancakes",
			description: "These Pancakes are light and fluffy with a soft crust and spongy texture. Delicious when served with butter and lots of pure maple syrup.",
			image:       "https://www.joyofbaking.com/images/pancakes.jpg",
			ingredients: []string{
				"1 cup (130 grams) all-purpose flour",
				"1 1/2 teaspoons baking powder",
				"1/4 teaspoon salt",
				"2 tablespoons (28 grams) granulated white sugar",
				"1 large egg, lightly beaten",
				"1 cup (240 ml) milk",
				"2 tablespoons (28 grams) unsalted butter, melted",
				"Plus extra melted butter for greasing the pan.",
			},
			steps:     6,
			firstStep: "In a large bowl whisk together the flour",
			lastStep:  "For Blueberry Pancakes: Sprinkle",
			lastKind:  "step",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := joyOfBakingFixture(t, test.path, test.url)
			if got := joyOfBakingField(t, ctx, "title"); got != test.title {
				t.Fatalf("title = %q, want %q", got, test.title)
			}
			if got := joyOfBakingField(t, ctx, "description"); got != test.description {
				t.Fatalf("description = %q, want %q", got, test.description)
			}
			if got := joyOfBakingField(t, ctx, "image"); got != test.image {
				t.Fatalf("image = %q, want %q", got, test.image)
			}
			if got := joyOfBakingField(t, ctx, "ingredients"); !reflect.DeepEqual(got, test.ingredients) {
				t.Fatalf("ingredients = %#v, want %#v", got, test.ingredients)
			}
			steps := joyOfBakingField(t, ctx, "instructions").([]schema.Instruction)
			if len(steps) != test.steps {
				t.Fatalf("instructions = %d steps, want %d: %#v", len(steps), test.steps, steps)
			}
			if !strings.HasPrefix(steps[0].Text, test.firstStep) {
				t.Fatalf("first instruction = %q, want prefix %q", steps[0].Text, test.firstStep)
			}
			if !strings.HasPrefix(steps[len(steps)-1].Text, test.lastStep) {
				t.Fatalf("last instruction = %q, want prefix %q", steps[len(steps)-1].Text, test.lastStep)
			}
			if got := steps[len(steps)-1].Kind; got != test.lastKind {
				t.Fatalf("last instruction kind = %q, want %q", got, test.lastKind)
			}
			for _, step := range steps {
				if strings.Contains(step.Text, "View comments") || strings.Contains(step.Text, "Albala") {
					t.Fatalf("instruction contains page chrome: %q", step.Text)
				}
			}
			if got := joyOfBakingField(t, ctx, "category"); !reflect.DeepEqual(got, []string{}) {
				t.Fatalf("category = %#v, want empty slice", got)
			}
		})
	}
}
