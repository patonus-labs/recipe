package sites

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

type jadlonomiaExpectedStep struct {
	Name     string `json:"name"`
	Text     string `json:"text"`
	ImageURL string `json:"imageUrl"`
	Kind     string `json:"kind"`
}

type jadlonomiaExpected struct {
	Description  string                   `json:"description"`
	Ingredients  []string                 `json:"ingredients"`
	Instructions []jadlonomiaExpectedStep `json:"instructions"`
	Categories   []string                 `json:"categories"`
}

func TestJadlonomiaFixtures(t *testing.T) {
	fixtures := []struct {
		html     string
		expected string
	}{
		{"../../testdata/sites/jadlonomia.com/bob-tofu-po-koreansku.html", "../../testdata/sites/jadlonomia.com/bob-tofu-po-koreansku.expected.json"},
		{"../../testdata/sites/jadlonomia.com/szybka-meksykanska-kukurydza.html", "../../testdata/sites/jadlonomia.com/szybka-meksykanska-kukurydza.expected.json"},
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
		var want jadlonomiaExpected
		if unmarshalErr := json.Unmarshal(data, &want); unmarshalErr != nil {
			t.Fatal(unmarshalErr)
		}
		ctx := testContext(t, string(html))

		value, handled, err := jadlonomiaScraper.Fields["description"](ctx)
		if err != nil || !handled || value != want.Description {
			t.Fatalf("%s description = %#v handled=%v err=%v, want %q", fixture.html, value, handled, err, want.Description)
		}
		value, handled, err = jadlonomiaScraper.Fields["ingredients"](ctx)
		if err != nil || !handled || !reflect.DeepEqual(value, want.Ingredients) {
			t.Fatalf("%s ingredients = %#v handled=%v err=%v, want %#v", fixture.html, value, handled, err, want.Ingredients)
		}
		value, handled, err = jadlonomiaScraper.Fields["category"](ctx)
		if err != nil || !handled || !reflect.DeepEqual(value, want.Categories) {
			t.Fatalf("%s category = %#v handled=%v err=%v, want %#v", fixture.html, value, handled, err, want.Categories)
		}
		value, handled, err = jadlonomiaScraper.Fields["instructions"](ctx)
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
