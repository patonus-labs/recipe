package sites

// OmnivoresCookbook ports recipe_scrapers.OmnivoresCookbook for
// omnivorescookbook.com.
var omnivoresCookbookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, "li.wprm-recipe-ingredient"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:description']", "content"), true, nil
		},
	},
}
