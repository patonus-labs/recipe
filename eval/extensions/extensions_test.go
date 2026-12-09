// Package extensions verifies the rcpr parser ports against their committed
// fixtures. Upstream parity remains the job of eval/conformance; this package
// covers hosts that are not part of the pinned recipe-scrapers corpus.
package extensions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe"
	"github.com/patonus-labs/recipe/eval/internal/manifest"
)

type expected struct {
	Name             string         `json:"name"`
	Description      string         `json:"description"`
	ImageURL         string         `json:"imageUrl"`
	Ingredients      []string       `json:"ingredients"`
	Instructions     []expectedStep `json:"instructions"`
	Categories       []string       `json:"categories"`
	IngredientCount  int            `json:"ingredientCount"`
	InstructionCount int            `json:"instructionCount"`
}

type expectedStep struct {
	Name     string `json:"name,omitempty"`
	Text     string `json:"text"`
	ImageURL string `json:"imageUrl,omitempty"`
	Kind     string `json:"kind,omitempty"`
}

type metaEntry struct {
	URL  string `json:"url"`
	HTML string `json:"html"`
}

func TestRCPRFixtures(t *testing.T) {
	root := filepath.Clean(filepath.Join("..", ".."))
	m, err := manifest.Load("manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	if problems := manifest.Validate(m, nil, ""); len(problems) > 0 {
		t.Fatalf("manifest: %v", problems)
	}
	registered := registeredSites(t, root)

	for _, site := range m.Sites {
		site := site
		if len(site.Hosts) == 0 {
			t.Fatalf("%s has no hosts", site.PythonClass)
		}
		host := site.Hosts[0]
		for _, candidate := range site.Hosts {
			if registered[candidate] != site.GoFile {
				t.Errorf("%s: sites.json maps %q to %q, manifest says %q", host, candidate, registered[candidate], site.GoFile)
			}
		}
		urls := fixtureURLs(t, root, site.Fixtures)
		for _, fixture := range site.Fixtures {
			fixture := fixture
			t.Run(host+"/"+strings.TrimSuffix(filepath.Base(fixture), ".html"), func(t *testing.T) {
				htmlPath := filepath.Join(root, fixture)
				expectedPath := strings.TrimSuffix(htmlPath, ".html") + ".expected.json"
				html, err := os.ReadFile(htmlPath)
				if err != nil {
					t.Fatal(err)
				}
				var want expected
				data, err := os.ReadFile(expectedPath)
				if err != nil {
					t.Fatal(err)
				}
				if unmarshalErr := json.Unmarshal(data, &want); unmarshalErr != nil {
					t.Fatal(unmarshalErr)
				}
				got, err := recipe.Scrape(html, urls[fixture])
				if err != nil {
					t.Fatalf("Scrape: %v", err)
				}
				check(t, got, want)
			})
		}
	}
}

func check(t *testing.T, got *recipe.Recipe, want expected) {
	t.Helper()
	if got.Title != want.Name {
		t.Errorf("title = %q, want %q", got.Title, want.Name)
	}
	if got.Description != want.Description {
		t.Errorf("description = %q, want %q", got.Description, want.Description)
	}
	if got.Image != want.ImageURL {
		t.Errorf("image = %q, want %q", got.Image, want.ImageURL)
	}
	if !equalStrings(got.Ingredients, want.Ingredients) {
		t.Errorf("ingredients = %#v, want %#v", got.Ingredients, want.Ingredients)
	}
	wantTexts := make([]string, 0, len(want.Instructions))
	for _, step := range want.Instructions {
		wantTexts = append(wantTexts, step.Text)
	}
	if !equalStrings(got.Instructions, wantTexts) {
		t.Errorf("instructions = %#v, want %#v", got.Instructions, wantTexts)
	}
	if len(got.InstructionsStructured) != len(want.Instructions) {
		t.Errorf("structured instructions = %d, want %d", len(got.InstructionsStructured), len(want.Instructions))
	}
	for i := range got.InstructionsStructured {
		if i >= len(want.Instructions) {
			break
		}
		gotStep := got.InstructionsStructured[i]
		wantStep := want.Instructions[i]
		if gotStep.Name != wantStep.Name || gotStep.Text != wantStep.Text || gotStep.ImageURL != wantStep.ImageURL || string(gotStep.Kind) != wantStep.Kind {
			t.Errorf("instruction %d = %#v, want %#v", i, gotStep, wantStep)
		}
	}
	if !equalStrings(got.Categories, want.Categories) {
		t.Errorf("categories = %#v, want %#v", got.Categories, want.Categories)
	}
}

func equalStrings(first, second []string) bool {
	first = compact(first)
	second = compact(second)
	return reflect.DeepEqual(first, second)
}

func compact(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			out = append(out, value)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func fixtureURLs(t testing.TB, root string, fixtures []string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, fixture := range fixtures {
		dir := filepath.Dir(filepath.Join(root, fixture))
		data, err := os.ReadFile(filepath.Join(dir, "metadata.json"))
		if err != nil {
			t.Fatal(err)
		}
		var entries []metaEntry
		if err := json.Unmarshal(data, &entries); err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			out[filepath.Join(filepath.Dir(fixture), entry.HTML)] = entry.URL
		}
	}
	return out
}

type sitesAggregate struct {
	Sites []struct {
		Hosts  []string `json:"hosts"`
		GoFile string   `json:"go_file"`
	} `json:"sites"`
}

func registeredSites(t testing.TB, root string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "sites.json"))
	if err != nil {
		t.Fatal(err)
	}
	var aggregate sitesAggregate
	if err := json.Unmarshal(data, &aggregate); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, site := range aggregate.Sites {
		for _, host := range site.Hosts {
			out[host] = site.GoFile
		}
	}
	return out
}
