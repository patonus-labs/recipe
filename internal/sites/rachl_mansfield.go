package sites

import (
	"github.com/patonus-labs/recipe/internal/normalize"
)

var rachlMansfieldScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"total_time": rachlMansfieldTotalTime,
	},
}

func rachlMansfieldTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	raw := ctx.Schema.Raw()
	prep, err := rachlMansfieldSchemaMinutes(raw, "prepTime")
	if err != nil {
		return nil, true, err
	}
	cook, err := rachlMansfieldSchemaMinutes(raw, "cookTime")
	if err != nil {
		return nil, true, err
	}
	return prep + cook, true, nil
}

func rachlMansfieldSchemaMinutes(raw map[string]any, key string) (int, error) {
	value, ok := raw[key]
	if !ok {
		return 0, normalize.ErrElementNotFound
	}
	minutes, found, err := normalize.Minutes(value)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, nil
	}
	return minutes, nil
}
