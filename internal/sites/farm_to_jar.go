package sites

// FarmToJar ports recipe_scrapers.FarmToJar.
var farmToJarScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[name='author']", "content"), true, nil
		},
		"equipment": Equipment,
	},
}
