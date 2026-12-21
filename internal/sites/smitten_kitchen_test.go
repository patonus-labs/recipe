package sites

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func smittenKitchenFixture(t *testing.T, path, pageURL string) *Context {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx := testContext(t, string(data))
	ctx.URL = pageURL
	return ctx
}

func smittenKitchenField(t *testing.T, ctx *Context, field string) any {
	t.Helper()
	value, handled, err := smittenKitchenScraper.Fields[field](ctx)
	if err != nil || !handled {
		t.Fatalf("%s: handled=%v err=%v", field, handled, err)
	}
	return value
}

func TestSmittenKitchenFixtureFields(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		url         string
		description string
		categories  []string
		steps       int
		firstStep   string
		lastStep    string
	}{
		{
			name:        "everyday meatballs",
			path:        "../../testdata/sites/smittenkitchen.com/everyday-meatballs.html",
			url:         "https://smittenkitchen.com/2016/02/everyday-meatballs/",
			description: "My go-to meatballs are one-bowl, one-pot, frying-free and have so much flavor, they work as a standalone dish, you know, with a side of salad.",
			categories: []string{
				"Beef",
				"Best of Smitten Kitchen",
				"Dinner",
				"Italian",
				"Kid Favorites",
				"Meat",
				"Pork",
				"Weeknight Favorite",
			},
			steps:     8,
			firstStep: "Place meat, crumbs, milk or water",
			lastStep:  "with garlic bread",
		},
		{
			name:        "confetti cookies",
			path:        "../../testdata/sites/smittenkitchen.com/confetti-cookies.html",
			url:         "https://smittenkitchen.com/2016/05/confetti-cookies/",
			description: "These really easy sprinkle cookies are plush, complex, fragrant, and also, you know, really cute decked out in holiday sprinkles. You’re going to love them.",
			categories:  []string{"Best of Smitten Kitchen", "Cookie", "Food Gifts"},
			steps:       4,
			firstStep:   "To make in a food processor",
			lastStep:    "Transfer balls of sprinkle-coated dough",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := smittenKitchenFixture(t, test.path, test.url)
			if got := smittenKitchenField(t, ctx, "description"); got != test.description {
				t.Fatalf("description = %q, want %q", got, test.description)
			}
			if got := smittenKitchenField(t, ctx, "category"); !reflect.DeepEqual(got, test.categories) {
				t.Fatalf("category = %#v, want %#v", got, test.categories)
			}
			steps := smittenKitchenField(t, ctx, "instructions").([]schema.Instruction)
			if len(steps) != test.steps {
				t.Fatalf("instructions = %d steps, want %d: %#v", len(steps), test.steps, steps)
			}
			if !strings.HasPrefix(steps[0].Text, test.firstStep) {
				t.Fatalf("first instruction = %q, want prefix %q", steps[0].Text, test.firstStep)
			}
			if !strings.HasPrefix(steps[len(steps)-1].Text, test.lastStep) {
				t.Fatalf("last instruction = %q, want prefix %q", steps[len(steps)-1].Text, test.lastStep)
			}
			for _, step := range steps {
				if step.Text == "" || step.Kind != "step" {
					t.Fatalf("unexpected instruction %#v", step)
				}
			}
		})
	}
}
