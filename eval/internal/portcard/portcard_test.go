package portcard

import (
	"testing"

	"github.com/patonus-labs/recipe/eval/internal/model"
)

func TestBuild(t *testing.T) {
	sites := &model.SiteManifest{Sites: []model.Site{{
		Hosts:             []string{"example.com"},
		PythonClass:       "Example",
		PythonModule:      "recipe_scrapers.example",
		Status:            "not_started",
		ImplementedFields: []string{"title"},
		KnownBugs:         []string{"PYBUG-0001"},
	}}}
	cases := []model.BaselineCase{
		{CaseID: "example.com/one", Host: "example.com", Fields: map[string]model.FieldResult{
			"title": {Implemented: true, Value: "Example"},
		}},
		{CaseID: "other.com/one", Host: "other.com"},
	}
	card, err := Build("Example", sites, cases)
	if err != nil {
		t.Fatal(err)
	}
	if len(card.Cases) != 1 || card.Cases[0].CaseID != "example.com/one" {
		t.Fatalf("cases = %+v", card.Cases)
	}
	if card.Cases[0].Fields["title"].Value != "Example" {
		t.Fatalf("field = %+v", card.Cases[0].Fields["title"])
	}
}
