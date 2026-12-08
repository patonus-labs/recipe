package sites

var gesundAktivScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return gesundAktivSiteName(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, "div.news-recipes-indgredients li"), true, nil
		},
	},
}

func gesundAktivSiteName(ctx *Context) string {
	if ctx == nil {
		return ""
	}
	if ctx.Schema != nil {
		if name, err := ctx.Schema.SiteName(); err == nil && name != "" {
			return name
		}
	}
	if ctx.OpenGraph != nil {
		if name, err := ctx.OpenGraph.SiteName(); err == nil && name != "" {
			return name
		}
	}
	return ""
}
