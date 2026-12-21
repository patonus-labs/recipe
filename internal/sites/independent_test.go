package sites

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

type independentExpectedStep struct {
	Name     string `json:"name"`
	Text     string `json:"text"`
	ImageURL string `json:"imageUrl"`
	Kind     string `json:"kind"`
}

type independentExpected struct {
	Name         string                    `json:"name"`
	Description  string                    `json:"description"`
	ImageURL     string                    `json:"imageUrl"`
	Ingredients  []string                  `json:"ingredients"`
	Instructions []independentExpectedStep `json:"instructions"`
	Categories   []string                  `json:"categories"`
}

func TestIndependentFixtures(t *testing.T) {
	fixtures := []struct {
		html     string
		expected string
	}{
		{"../../testdata/sites/independent.co.uk/vegan-banana-bread.html", "../../testdata/sites/independent.co.uk/vegan-banana-bread.expected.json"},
		{"../../testdata/sites/independent.co.uk/maple-cinnamon-granola.html", "../../testdata/sites/independent.co.uk/maple-cinnamon-granola.expected.json"},
	}
	for _, fixture := range fixtures {
		html, err := os.ReadFile(fixture.html)
		if err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(fixture.expected)
		if err != nil {
			t.Fatal(err)
		}
		var want independentExpected
		if unmarshalErr := json.Unmarshal(data, &want); unmarshalErr != nil {
			t.Fatal(unmarshalErr)
		}
		ctx := testContext(t, string(html))

		for field, wantValue := range map[string]string{
			"title":       want.Name,
			"description": want.Description,
			"image":       want.ImageURL,
		} {
			value, handled, fieldErr := independentScraper.Fields[field](ctx)
			if fieldErr != nil || !handled || value != wantValue {
				t.Fatalf("%s %s = %#v handled=%v err=%v, want %q", fixture.html, field, value, handled, fieldErr, wantValue)
			}
		}

		value, handled, err := independentScraper.Fields["category"](ctx)
		if err != nil || !handled || !reflect.DeepEqual(value, want.Categories) {
			t.Fatalf("%s category = %#v handled=%v err=%v, want %#v", fixture.html, value, handled, err, want.Categories)
		}
		value, handled, err = independentScraper.Fields["ingredients"](ctx)
		if err != nil || !handled || !reflect.DeepEqual(value, want.Ingredients) {
			t.Fatalf("%s ingredients = %#v handled=%v err=%v, want %#v", fixture.html, value, handled, err, want.Ingredients)
		}
		value, handled, err = independentScraper.Fields["instructions"](ctx)
		if err != nil || !handled {
			t.Fatalf("%s instructions: handled=%v err=%v", fixture.html, handled, err)
		}
		steps, ok := value.([]schema.Instruction)
		if !ok || len(steps) != len(want.Instructions) {
			t.Fatalf("%s instructions = %#v, want %d steps", fixture.html, value, len(want.Instructions))
		}
		for i, step := range steps {
			wantStep := want.Instructions[i]
			if step.Name != wantStep.Name || step.Text != wantStep.Text ||
				step.ImageURL != wantStep.ImageURL || step.Kind != wantStep.Kind {
				t.Fatalf("%s instruction %d = %#v, want %#v", fixture.html, i, step, wantStep)
			}
		}
	}
}
