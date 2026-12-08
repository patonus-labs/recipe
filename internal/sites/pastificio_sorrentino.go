package sites

import "strings"

// PastificioSorrentino ports recipe_scrapers.PastificioSorrentino for
// pastificiosorrentino.com.
var pastificioSorrentinoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return pastificioSorrentinoInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Pastificio Sorrentino", true, nil
		},
	},
}

func pastificioSorrentinoInstructions(ctx *Context) string {
	if ctx != nil && ctx.Schema != nil {
		if instructions := ctx.Schema.Instructions(); instructions != "" {
			return instructions
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.Join(Texts(ctx, ".come-preparare li"), "\n")
}
