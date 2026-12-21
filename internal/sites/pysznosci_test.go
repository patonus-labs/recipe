package sites

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

type pysznosciExpectedStep struct {
	Name     string `json:"name,omitempty"`
	Text     string `json:"text"`
	ImageURL string `json:"imageUrl,omitempty"`
	Kind     string `json:"kind,omitempty"`
}

type pysznosciExpected struct {
	Name         string                  `json:"name"`
	Description  string                  `json:"description"`
	ImageURL     string                  `json:"imageUrl"`
	Ingredients  []string                `json:"ingredients"`
	Instructions []pysznosciExpectedStep `json:"instructions"`
	Categories   []string                `json:"categories"`
}

func TestPysznosciFixtureFields(t *testing.T) {
	for _, slug := range []string{"domowy-smalec", "zupa-gulaszowa"} {
		slug := slug
		t.Run(slug, func(t *testing.T) {
			dir := filepath.Join("..", "..", "testdata", "sites", "pysznosci.pl")
			html, err := os.ReadFile(filepath.Join(dir, slug+".html"))
			if err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(filepath.Join(dir, slug+".expected.json"))
			if err != nil {
				t.Fatal(err)
			}
			var want pysznosciExpected
			if unmarshalErr := json.Unmarshal(data, &want); unmarshalErr != nil {
				t.Fatal(unmarshalErr)
			}
			ctx := testContext(t, string(html))

			value, handled, err := pysznosciScraper.Fields["title"](ctx)
			if err != nil || !handled {
				t.Fatalf("title: handled=%v err=%v", handled, err)
			}
			if value != want.Name {
				t.Errorf("title = %q, want %q", value, want.Name)
			}

			value, handled, err = pysznosciScraper.Fields["description"](ctx)
			if err != nil || !handled {
				t.Fatalf("description: handled=%v err=%v", handled, err)
			}
			if value != want.Description {
				t.Errorf("description = %q, want %q", value, want.Description)
			}

			value, handled, err = pysznosciScraper.Fields["image"](ctx)
			if err != nil || !handled {
				t.Fatalf("image: handled=%v err=%v", handled, err)
			}
			if value != want.ImageURL {
				t.Errorf("image = %q, want %q", value, want.ImageURL)
			}

			value, handled, err = pysznosciScraper.Fields["category"](ctx)
			if err != nil || !handled {
				t.Fatalf("category: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, want.Categories) {
				t.Errorf("categories = %#v, want %#v", value, want.Categories)
			}

			value, handled, err = pysznosciScraper.Fields["ingredients"](ctx)
			if err != nil || !handled {
				t.Fatalf("ingredients: handled=%v err=%v", handled, err)
			}
			if !reflect.DeepEqual(value, want.Ingredients) {
				t.Errorf("ingredients = %#v, want %#v", value, want.Ingredients)
			}

			value, handled, err = pysznosciScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			gotSteps := value.([]schema.Instruction)
			if len(gotSteps) != len(want.Instructions) {
				t.Fatalf("instructions = %d, want %d", len(gotSteps), len(want.Instructions))
			}
			for i, step := range gotSteps {
				got := pysznosciExpectedStep{
					Name:     step.Name,
					Text:     step.Text,
					ImageURL: step.ImageURL,
					Kind:     step.Kind,
				}
				if got != want.Instructions[i] {
					t.Errorf("instruction %d = %#v, want %#v", i, got, want.Instructions[i])
				}
			}
		})
	}
}
