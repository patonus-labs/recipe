package sites

import (
	"errors"
	"fmt"
	"strings"
)

var kFoodsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  kFoodsIngredients,
		"instructions": kFoodsInstructions,
		"language": func(ctx *Context) (any, bool, error) {
			// PYBUG-0014: upstream raises; the intended result is no language.
			return nil, true, errors.New("kfoods: language not provided by website")
		},
	},
}

func kFoodsIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, nil
	}
	raw := ctx.Schema.Raw()
	value, ok := raw["recipeIngredient"]
	if !ok || value == nil {
		return nil, true, nil
	}
	items, isList := value.([]any)
	if !isList {
		return value, true, nil
	}
	if len(items) == 1 {
		if combined, ok := items[0].(string); ok && strings.Contains(combined, "\n") {
			return strings.Split(combined, "\n"), true, nil
		}
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok {
			out = append(out, text)
			continue
		}
		out = append(out, fmt.Sprint(item))
	}
	return out, true, nil
}

func kFoodsInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimSpace(line)
	}
	return strings.Join(lines, "\n"), true, nil
}
