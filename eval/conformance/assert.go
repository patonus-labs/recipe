package conformance

import (
	"strings"
	"time"

	"github.com/patonus-labs/recipe"
	"github.com/patonus-labs/recipe/eval/internal/compare"
	"github.com/patonus-labs/recipe/eval/internal/manifest"
	"github.com/patonus-labs/recipe/eval/internal/model"
)

// Fixes maps a case ID and field to the correctness-phase expected value.
type Fixes map[string]map[string]any

// LoadFixes reads fixed bug-registry entries from dir.
func LoadFixes(dir string) (Fixes, error) {
	bugs, err := manifest.LoadBugs(dir)
	if err != nil {
		return nil, err
	}
	fixes := Fixes{}
	for _, bug := range bugs {
		if bug.PortStatus != "fixed" {
			continue
		}
		for _, fix := range bug.Fixes {
			fields := fixes[fix.CaseID]
			if fields == nil {
				fields = map[string]any{}
				fixes[fix.CaseID] = fields
			}
			fields[fix.Field] = fix.ExpectedValue
		}
	}
	return fixes, nil
}

// Check compares a Go recipe against one fixture's expected JSON.
func Check(c Case, got *recipe.Recipe, opts compare.Options) compare.CaseResult {
	return CheckWithFixes(c, got, nil, opts)
}

// CheckWithFixes compares against the Python expectations after applying the
// registered correctness fixes for the case.
func CheckWithFixes(c Case, got *recipe.Recipe, fixes Fixes, opts compare.Options) compare.CaseResult {
	py := model.BaselineCase{
		CaseID: c.ID,
		Host:   c.Host,
		Fields: make(map[string]model.FieldResult, len(c.Expected)),
	}
	for field, value := range c.Expected {
		if !knownField(field) {
			continue
		}
		py.Fields[field] = model.FieldResult{Value: value}
	}
	for field, value := range fixes[c.ID] {
		if !knownField(field) {
			continue
		}
		py.Fields[field] = model.FieldResult{Value: value}
	}
	return compare.Case(py, Prediction(got), opts)
}

// Prediction converts the public result into the eval prediction shape.
func Prediction(r *recipe.Recipe) model.Prediction {
	out := model.Prediction{Fields: map[string]model.PredictionField{}}
	if r == nil {
		return out
	}
	missing := make(map[string]bool, len(r.Missing))
	for _, field := range r.Missing {
		missing[string(field)] = true
	}
	put := func(field string, value any) {
		if missing[field] {
			value = nil
		}
		out.Fields[field] = model.PredictionField{Value: value}
	}
	put(model.FieldTitle, r.Title)
	put(model.FieldDescription, r.Description)
	put(model.FieldAuthor, r.Author)
	put(model.FieldSiteName, r.SiteName)
	put(model.FieldLanguage, r.Language)
	put(model.FieldHost, r.Host)
	put(model.FieldCanonicalURL, r.CanonicalURL)
	put(model.FieldImage, r.Image)
	put(model.FieldIngredients, stringsToAny(r.Ingredients))
	put(model.FieldInstructionsList, stringsToAny(r.Instructions))
	put(model.FieldInstructions, strings.Join(r.Instructions, "\n"))
	put(model.FieldIngredientGroups, groupsToAny(r.IngredientGroups))
	put(model.FieldCategory, r.Category)
	put(model.FieldCuisine, r.Cuisine)
	put(model.FieldYields, r.Yields)
	put(model.FieldPrepTime, durationMinutes(r.PrepTime))
	put(model.FieldCookTime, durationMinutes(r.CookTime))
	put(model.FieldTotalTime, durationMinutes(r.TotalTime))
	put(model.FieldRatings, ratingValue(r.RatingValue))
	put(model.FieldRatingsCount, ratingCount(r.RatingCount))
	put(model.FieldNutrients, r.Nutrients)
	put(model.FieldEquipment, stringsToAny(r.Equipment))
	put(model.FieldKeywords, stringsToAny(r.Keywords))
	put(model.FieldDietaryRestrictions, stringsToAny(r.DietaryRestrictions))
	put(model.FieldCookingMethod, r.CookingMethod)
	put(model.FieldNotes, stringsToAny(r.Notes))
	return out
}

// PassingStatus reports whether a comparison status counts as a match for a
// ported site.
func PassingStatus(status string) bool {
	switch status {
	case "equal", "equal_normalized", "equal_heavy", "semantic_equal", "ordering_only":
		return true
	default:
		return false
	}
}

func knownField(field string) bool {
	for _, candidate := range model.Fields {
		if candidate == field {
			return true
		}
	}
	return false
}

func durationMinutes(value time.Duration) any {
	if value == 0 {
		return nil
	}
	return int(value / time.Minute)
}

func ratingValue(value *float64) any {
	if value == nil {
		return nil
	}
	return *value
}

func ratingCount(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func stringsToAny(values []string) []any {
	if values == nil {
		return nil
	}
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = value
	}
	return out
}

func groupsToAny(groups []recipe.IngredientGroup) []any {
	if groups == nil {
		return nil
	}
	out := make([]any, len(groups))
	for i, group := range groups {
		out[i] = map[string]any{
			"purpose":     group.Purpose,
			"ingredients": stringsToAny(group.Ingredients),
		}
	}
	return out
}
