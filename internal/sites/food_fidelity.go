package sites

var foodFidelityScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			return Attr(ctx, "img[data-pin-description]", "data-pin-description"), true, nil
		},
	},
}
