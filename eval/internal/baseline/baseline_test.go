package baseline

import (
	"testing"

	"github.com/patonus-labs/recipe/eval/internal/model"
)

func TestSummarize(t *testing.T) {
	cases := []model.BaselineCase{
		{
			CaseID:        "a/1",
			Host:          "a",
			SupportedOnly: true,
			SchemaPresent: true,
			Fields: map[string]model.FieldResult{
				"title": {Value: "One", DurationMS: 1},
				"image": {Error: &model.Error{Type: "Error"}, DurationMS: 2},
			},
		},
		{
			CaseID: "b/1",
			Host:   "b",
			Fields: map[string]model.FieldResult{
				"title": {Value: "Two", Implemented: true, ImplementedBy: strptr("B"), DurationMS: 3},
				"image": {Value: "x", ExpectedMatch: boolptr(false), DurationMS: 4},
			},
		},
	}
	s := Summarize(cases, 10)
	if s.Cases != 2 || s.Sites != 2 || s.Supported != 1 || s.SchemaPresent != 1 {
		t.Fatalf("summary = %+v", s)
	}
	if len(s.Mismatches) != 1 || s.MismatchCount != 1 {
		t.Fatalf("mismatches = %+v", s.Mismatches)
	}
}

func strptr(s string) *string { return &s }
func boolptr(b bool) *bool    { return &b }
