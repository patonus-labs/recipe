package compare

import (
	"testing"

	"github.com/patonus-labs/recipe/eval/internal/model"
)

func TestLightAndHeavy(t *testing.T) {
	if got := Light("  A&amp;B\u00a0 c  "); got != "A&B c" {
		t.Fatalf("Light = %q", got)
	}
	if got := Heavy("Crème brûlée!"); got != "creme brulee" {
		t.Fatalf("Heavy = %q", got)
	}
}

func TestCompareCoreFields(t *testing.T) {
	py := model.BaselineCase{
		CaseID: "example.com/one",
		Host:   "example.com",
		Fields: map[string]model.FieldResult{
			"title":             {Value: "Café Cake"},
			"ingredients":       {Value: []any{"1 cup flour", "2 eggs"}},
			"instructions_list": {Value: []any{"Mix.", "Bake."}},
			"image":             {Value: "https://example.com/a.jpg"},
		},
	}
	goPred := model.Prediction{
		CaseID: "example.com/one",
		Fields: map[string]model.PredictionField{
			"title":             {Value: "Café Cake"}, // decomposed accent
			"ingredients":       {Value: []any{"1 cup flour", "2 eggs"}},
			"instructions_list": {Value: []any{"Mix.", "Bake."}},
			"image":             {Value: "https://EXAMPLE.com/a.jpg"},
		},
	}
	got := CompareCase(py, goPred, Options{})
	if !got.Pass {
		t.Fatalf("expected pass, got critical=%d fields=%+v", got.Critical, got.Fields)
	}
}

func TestCompareListF1(t *testing.T) {
	py := model.BaselineCase{
		CaseID: "example.com/one",
		Host:   "example.com",
		Fields: map[string]model.FieldResult{
			"ingredients": {Value: []any{"1 cup flour", "2 eggs", "1 tsp salt"}},
		},
	}
	goPred := model.Prediction{
		CaseID: "example.com/one",
		Fields: map[string]model.PredictionField{
			"ingredients": {Value: []any{"1 cup flour", "2 large eggs"}},
		},
	}
	got := CompareCase(py, goPred, Options{FuzzyThreshold: 0.5})
	if len(got.Fields) != 1 {
		t.Fatalf("fields = %+v", got.Fields)
	}
	if got.Fields[0].Score == 0 {
		t.Fatalf("expected non-zero list score")
	}
}

func TestCompareErrors(t *testing.T) {
	py := model.BaselineCase{
		CaseID: "example.com/one",
		Fields: map[string]model.FieldResult{
			"ratings": {Error: &model.Error{Type: "SchemaOrgException"}},
		},
	}
	goPred := model.Prediction{
		CaseID: "example.com/one",
		Fields: map[string]model.PredictionField{
			"ratings": {Error: &model.Error{Type: "SchemaOrgException"}},
		},
	}
	got := CompareCase(py, goPred, Options{})
	if len(got.Fields) != 1 || got.Fields[0].Status != "equal" {
		t.Fatalf("got %+v", got.Fields)
	}
}
