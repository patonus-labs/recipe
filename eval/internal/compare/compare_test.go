package compare

import (
	"context"
	"runtime"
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
	got := Case(py, goPred, Options{})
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
	got := Case(py, goPred, Options{FuzzyThreshold: 0.5})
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
	got := Case(py, goPred, Options{})
	if len(got.Fields) != 1 || got.Fields[0].Status != "equal" {
		t.Fatalf("got %+v", got.Fields)
	}
}

func TestCandidateErrorMarksFieldsAsDiff(t *testing.T) {
	py := model.BaselineCase{
		CaseID: "example.com/one",
		Host:   "example.com",
		Fields: map[string]model.FieldResult{
			"title":       {Value: "Cake"},
			"ingredients": {Value: []any{"flour"}},
		},
	}
	pred := model.Prediction{
		CaseID: "example.com/one",
		Error:  &model.Error{Type: "ErrNotFound", Message: "skeleton"},
	}
	got := Case(py, pred, Options{})
	if got.Pass {
		t.Fatal("candidate error case passed")
	}
	if got.ErrorType != "ErrNotFound" {
		t.Fatalf("ErrorType = %q, want ErrNotFound", got.ErrorType)
	}
	for _, field := range got.Fields {
		if field.Status != "error_difference" {
			t.Fatalf("%s status = %q, want error_difference", field.Field, field.Status)
		}
	}
	summary := Summarize([]CaseResult{got})
	if summary.CaseErrorCount != 1 || len(summary.CaseErrors) != 1 || summary.CaseErrors[0].Count != 1 {
		t.Fatalf("summary errors = %+v", summary)
	}
}

func TestUnavailableMatchesAbsent(t *testing.T) {
	py := model.BaselineCase{CaseID: "example.com/one", Fields: map[string]model.FieldResult{
		"equipment": {Error: &model.Error{Type: "NotImplementedError"}},
	}}
	goPred := model.Prediction{CaseID: "example.com/one", Fields: map[string]model.PredictionField{
		"equipment": {Value: nil},
	}}
	got := Case(py, goPred, Options{})
	if len(got.Fields) != 1 || got.Fields[0].Status != "equal" {
		t.Fatalf("fields = %+v", got.Fields)
	}
}

func TestMinutesParsesUnitStrings(t *testing.T) {
	for value, want := range map[string]float64{
		"10 minutes": 10,
		"1 hour":     60,
		"1.5 hours":  90,
		"15 min":     15,
	} {
		got, ok := minutes(value)
		if !ok || got != want {
			t.Fatalf("minutes(%q) = %v, %v; want %v", value, got, ok, want)
		}
	}
}

func TestRunCandidateDoesNotUseCallerSliceAfterReturn(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("test helper command is Unix-only")
	}
	cases := []model.Case{{ID: "case-1", Host: "example.com", URL: "example.com"}}
	preds, err := RunCandidate(context.Background(), []string{"cat"}, cases)
	if err != nil {
		t.Fatalf("RunCandidate: %v", err)
	}
	if len(preds) != 1 {
		t.Fatalf("predictions = %d, want 1", len(preds))
	}
	cases[0].ID = "mutated"
	if preds[0].CaseID != "" {
		t.Fatalf("prediction unexpectedly decoded case id: %q", preds[0].CaseID)
	}
}
