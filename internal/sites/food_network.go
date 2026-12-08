package sites

var foodNetworkScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return foodNetworkAuthor(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return foodNetworkSiteName(ctx), true, nil
		},
	},
}

func foodNetworkAuthor(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	if raw := ctx.Schema.Raw(); raw != nil {
		if notice, ok := raw["copyrightNotice"].(string); ok && notice != "" {
			return notice
		}
	}
	author, _ := ctx.Schema.Author()
	return author
}

func foodNetworkSiteName(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	author, _ := ctx.Schema.Author()
	return author
}
