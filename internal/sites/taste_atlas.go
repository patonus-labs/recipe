package sites

import "github.com/patonus-labs/recipe/internal/normalize"

var tasteAtlasScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return tasteAtlasDescription(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Taste Atlas", true, nil
		},
	},
}

func tasteAtlasDescription(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	description, err := ctx.Schema.Description()
	if err != nil {
		return ""
	}
	return normalize.String(description)
}
