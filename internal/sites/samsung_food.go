package sites

import (
	"errors"
	"regexp"
	"strings"
)

var samsungFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  samsungFoodIngredients,
		"instructions": samsungFoodInstructions,
		"nutrients":    samsungFoodNutrients,
	},
}

var (
	samsungFoodInstructionPrefix = regexp.MustCompile(`^\p{Nd}+\.\s*`)
	samsungFoodCalories          = regexp.MustCompile(`\p{Nd}+(\.\p{Nd}+)?`)
)

func samsungFoodIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return []string{}, true, nil
	}
	ingredients := ctx.Schema.Ingredients()
	out := make([]string, 0, len(ingredients))
	for _, ingredient := range ingredients {
		ingredient = strings.TrimLeft(ingredient, "- ")
		out = append(out, strings.TrimSpace(ingredient))
	}
	return out, true, nil
}

func samsungFoodInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, line := range lines {
		line = samsungFoodInstructionPrefix.ReplaceAllString(line, "")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cleaned = append(cleaned, line)
	}
	return strings.Join(cleaned, "\n"), true, nil
}

func samsungFoodNutrients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, errors.New("samsungfood: unexpected or missing nutrients data from schema")
	}
	nutrients := ctx.Schema.Nutrients()
	if len(nutrients) == 0 {
		return nil, true, errors.New("samsungfood: unexpected or missing nutrients data from schema")
	}
	out := make(map[string]string, len(nutrients))
	for nutrient, value := range nutrients {
		if strings.Contains(strings.ToLower(nutrient), "calories") {
			if match := samsungFoodCalories.FindString(value); match != "" {
				out["calories"] = match
			}
			continue
		}
		out[nutrient] = strings.Trim(value, `"`)
	}
	return out, true, nil
}
