package sites

import (
	"regexp"
	"strings"

	"github.com/patonus-labs/recipe/internal/grouping"
)

var (
	mindmegetteTitleSuffix = regexp.MustCompile(`(\s*\|\s*Mindmegette\.hu)+$`)
	mindmegetteStepName    = regexp.MustCompile(`(?i)^\d+\.\s*lépés$`)
)

// Mindmegette ports recipe_scrapers.Mindmegette for mindmegette.hu.
var mindmegetteScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"title":             mindmegetteTitle,
		"ingredient_groups": mindmegetteIngredientGroups,
		"instructions": func(ctx *Context) (any, bool, error) {
			return mindmegetteInstructions(ctx), true, nil
		},
	},
}

func mindmegetteTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	title, err := ctx.Schema.Title()
	if err != nil {
		return "", true, nil //nolint:nilerr // fall back to an empty title
	}
	return mindmegetteTitleSuffix.ReplaceAllString(title, ""), true, nil
}

func mindmegetteIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := []string{}
	if ctx != nil && ctx.Schema != nil {
		ingredients = ctx.Schema.Ingredients()
	}
	fallback := []grouping.Group{{Ingredients: ingredients}}
	if ctx == nil || ctx.DOM == nil {
		return fallback, true, nil
	}
	if !ctx.DOM.Has(".ingredients-wrapper .ingredients-group") {
		return fallback, true, nil
	}

	lowered := make([]string, len(ingredients))
	for i, ingredient := range ingredients {
		lowered[i] = strings.ToLower(ingredient)
	}
	groups, err := grouping.WithSelectorsDocument(
		lowered,
		ctx.DOM,
		".ingredients-wrapper .ingredients-group",
		".ingredients-wrapper .ingredients-meta",
	)
	if err != nil {
		return nil, true, err
	}

	unused := make([]int, len(ingredients))
	for i := range ingredients {
		unused[i] = i
	}
	for groupIndex := range groups {
		for itemIndex, item := range groups[groupIndex].Ingredients {
			matched := -1
			for _, candidate := range unused {
				if lowered[candidate] == item {
					matched = candidate
					break
				}
			}
			if matched < 0 {
				for candidate, ingredient := range lowered {
					if ingredient == item {
						matched = candidate
						break
					}
				}
			}
			if matched < 0 {
				continue
			}
			for i, candidate := range unused {
				if candidate == matched {
					unused = append(unused[:i], unused[i+1:]...)
					break
				}
			}
			groups[groupIndex].Ingredients[itemIndex] = ingredients[matched]
		}
	}
	return groups, true, nil
}

func mindmegetteInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if mindmegetteStepName.MatchString(line) {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}
