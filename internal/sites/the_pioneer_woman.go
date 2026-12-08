package sites

import "strings"

// ThePioneerWoman ports recipe_scrapers.ThePioneerWoman for
// thepioneerwoman.com.
var thePioneerWomanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients-body h3", ".ingredient-lists li")
		},
		"instructions": thePioneerWomanInstructions,
	},
}

// thePioneerWomanInstructions uses schema instructions and, only when they
// are empty, falls back to the .directions block text.
func thePioneerWomanInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return "", true, nil
	}
	if ctx.Schema != nil {
		if instructions := ctx.Schema.Instructions(); instructions != "" {
			return instructions, true, nil
		}
	}
	if ctx.DOM == nil {
		return "", true, nil
	}
	directions := ctx.DOM.Selection(".directions")
	if directions == nil {
		return "", true, nil
	}
	return strings.Join(ctx.DOM.TextNodes(directions), "\n"), true, nil
}
