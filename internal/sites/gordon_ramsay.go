package sites

import (
	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/schema"
)

// GordonRamsay registers gordonramsay.com as a supported site. The schema
// Recipe omits instructions and, on some pages, ingredients and category, so
// those fields are read from the visible recipe markup.
var gordonRamsayScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     gordonRamsayCategory,
		"ingredients":  gordonRamsayIngredients,
		"instructions": gordonRamsayInstructions,
	},
}

func gordonRamsayCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	category := Text(ctx, "ul.categories a.active span")
	if category == "" {
		return nil, false, nil
	}
	return category, true, nil
}

func gordonRamsayIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	values := Texts(ctx, "aside.recipe-ingredients ul.recipe-division li")
	items := make([]string, 0, len(values))
	for _, value := range values {
		if value != "" {
			items = append(items, value)
		}
	}
	if len(items) == 0 {
		return nil, false, nil
	}
	return items, true, nil
}

func gordonRamsayInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	values := Texts(ctx, "article.recipe-instructions ol.recipe-division li")
	steps := make([]schema.Instruction, 0, len(values))
	for _, text := range values {
		if text == "" {
			continue
		}
		steps = append(steps, schema.Instruction{
			Text: text,
			Kind: string(instruction.Classify(text)),
		})
	}
	if len(steps) == 0 {
		return nil, false, nil
	}
	return filterNoiseSteps(steps), true, nil
}
