package sites

import "strings"

var wellPlatedScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cuisine": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			cuisine, err := ctx.Schema.Cuisine()
			if err != nil {
				return nil, true, err
			}
			return strings.ReplaceAll(cuisine, ",", ", "), true, nil
		},
	},
}
