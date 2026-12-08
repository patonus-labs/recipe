package sites

import "strings"

// PingoDoce ports recipe_scrapers.PingoDoce for pingodoce.pt.
var pingoDoceScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return pingoDoceInstructions(ctx), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return "", true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			return "", true, nil
		},
	},
}

func pingoDoceInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.Join(ctx.DOM.Texts("div.step-description"), "\n")
}
