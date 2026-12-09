package main

import (
	"testing"

	"github.com/patonus-labs/recipe/eval/internal/model"
)

func TestApplyBugFixes(t *testing.T) {
	t.Parallel()
	cases := []model.BaselineCase{
		{
			CaseID: "example.com/recipe",
			Fields: map[string]model.FieldResult{
				"ratings": {Value: 97.7},
				"image":   {Value: "https://example.com/placeholder.jpg"},
			},
		},
	}
	bugs := []model.Bug{
		{
			ID:         "PYBUG-TEST",
			PortStatus: "fixed",
			Fixes: []model.BugFix{
				{CaseID: "example.com/recipe", Field: "ratings", ExpectedValue: 4.89},
				{CaseID: "example.com/recipe", Field: "image", ExpectedValue: nil},
			},
		},
		{
			ID:         "PYBUG-PENDING",
			PortStatus: "pending_site",
			Fixes:      []model.BugFix{{CaseID: "example.com/recipe", Field: "ratings", ExpectedValue: 1}},
		},
	}
	applyBugFixes(cases, bugs)
	if got := cases[0].Fields["ratings"].Value; got != 4.89 {
		t.Fatalf("ratings = %v, want 4.89", got)
	}
	if got := cases[0].Fields["image"].Value; got != nil {
		t.Fatalf("image = %v, want nil", got)
	}
}
