package sites

var fineDiningLoversScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return fineDiningLoversSiteName(ctx), true, nil
		},
	},
}

func fineDiningLoversSiteName(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return Attr(ctx, "a[rel~='home'][href='/'][title]", "title")
}
