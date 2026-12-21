package sites

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

type telegraphExpectedStep struct {
	Name     string `json:"name"`
	Text     string `json:"text"`
	ImageURL string `json:"imageUrl"`
	Kind     string `json:"kind"`
}

type telegraphExpected struct {
	Categories   []string                `json:"categories"`
	Instructions []telegraphExpectedStep `json:"instructions"`
}

func TestTelegraphFixtures(t *testing.T) {
	fixtures := []struct {
		html     string
		expected string
	}{
		{"../../testdata/sites/telegraph.co.uk/almond-citrus-cake.html", "../../testdata/sites/telegraph.co.uk/almond-citrus-cake.expected.json"},
		{"../../testdata/sites/telegraph.co.uk/roasted-peaches.html", "../../testdata/sites/telegraph.co.uk/roasted-peaches.expected.json"},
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
		var want telegraphExpected
		if unmarshalErr := json.Unmarshal(data, &want); unmarshalErr != nil {
			t.Fatal(unmarshalErr)
		}
		ctx := testContext(t, string(html))

		value, handled, err := telegraphScraper.Fields["category"](ctx)
		if err != nil || !handled {
			t.Fatalf("%s category: handled=%v err=%v", fixture.html, handled, err)
		}
		categories, ok := value.([]string)
		if !ok || len(categories) != len(want.Categories) {
			t.Fatalf("%s category = %#v, want %#v", fixture.html, value, want.Categories)
		}
		for i := range categories {
			if categories[i] != want.Categories[i] {
				t.Fatalf("%s category = %#v, want %#v", fixture.html, categories, want.Categories)
			}
		}

		value, handled, err = telegraphScraper.Fields["instructions"](ctx)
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
