package manifest

import (
	"testing"

	"github.com/patonus-labs/recipe/eval/internal/model"
)

func TestValidateManifest(t *testing.T) {
	m := &model.SiteManifest{}
	m.Sites = append(m.Sites, model.Site{
		Hosts:       []string{"example.com"},
		PythonClass: "Example",
		Status:      "ported",
		GoFile:      "internal/sites/example.go",
		Fixtures:    []string{"tests/test_data/example.com/one.testhtml"},
	})
	if problems := Validate(m, nil, "abc"); len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	m.Sites = append(m.Sites, model.Site{
		Hosts:       []string{"example.com"},
		PythonClass: "Duplicate",
		Status:      "excluded",
	})
	problems := Validate(m, nil, "abc")
	if len(problems) != 2 {
		t.Fatalf("expected duplicate + missing reason/review, got %v", problems)
	}
}
