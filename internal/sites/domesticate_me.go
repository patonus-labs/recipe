package sites

var domesticateMeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx != nil && ctx.Schema != nil {
				if author, err := ctx.Schema.Author(); err == nil && author != "" {
					return author, true, nil
				}
			}
			return Attr(ctx, "meta[name='author']", "content"), true, nil
		},
	},
}
