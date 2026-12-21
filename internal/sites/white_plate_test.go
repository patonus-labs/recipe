package sites

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

type whitePlateExpectedStep struct {
	Name     string `json:"name"`
	Text     string `json:"text"`
	ImageURL string `json:"imageUrl"`
	Kind     string `json:"kind"`
}

type whitePlateExpected struct {
	Name         string                   `json:"name"`
	Description  string                   `json:"description"`
	ImageURL     string                   `json:"imageUrl"`
	Ingredients  []string                 `json:"ingredients"`
	Instructions []whitePlateExpectedStep `json:"instructions"`
	Categories   []string                 `json:"categories"`
}

func TestWhitePlateFixtures(t *testing.T) {
	fixtures := []struct {
		html     string
		expected string
	}{
		{"../../testdata/sites/whiteplate.com/chalka.html", "../../testdata/sites/whiteplate.com/chalka.expected.json"},
		{"../../testdata/sites/whiteplate.com/pizza.html", "../../testdata/sites/whiteplate.com/pizza.expected.json"},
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
		var want whitePlateExpected
		if unmarshalErr := json.Unmarshal(data, &want); unmarshalErr != nil {
			t.Fatal(unmarshalErr)
		}
		ctx := testContext(t, string(html))

		checkWhitePlateString(t, ctx, "title", want.Name)
		checkWhitePlateString(t, ctx, "description", want.Description)
		checkWhitePlateString(t, ctx, "image", want.ImageURL)

		value, handled, err := whitePlateScraper.Fields["ingredients"](ctx)
		if err != nil || !handled || !reflect.DeepEqual(value, want.Ingredients) {
			t.Fatalf("%s ingredients = %#v handled=%v err=%v, want %#v", fixture.html, value, handled, err, want.Ingredients)
		}
		value, handled, err = whitePlateScraper.Fields["category"](ctx)
		if err != nil || !handled || !reflect.DeepEqual(value, want.Categories) {
			t.Fatalf("%s category = %#v handled=%v err=%v, want %#v", fixture.html, value, handled, err, want.Categories)
		}
		value, handled, err = whitePlateScraper.Fields["instructions"](ctx)
		if err != nil || !handled {
			t.Fatalf("%s instructions handled=%v err=%v", fixture.html, handled, err)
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

func checkWhitePlateString(t *testing.T, ctx *Context, field, want string) {
	t.Helper()
	value, handled, err := whitePlateScraper.Fields[field](ctx)
	if err != nil || !handled || value != want {
		t.Fatalf("%s = %#v handled=%v err=%v, want %q", field, value, handled, err, want)
	}
}
