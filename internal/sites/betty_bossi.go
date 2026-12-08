package sites

var bettyBossiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return "", true, nil
			}
			author, err := ctx.Schema.Author()
			if err != nil {
				return nil, true, err
			}
			return author, true, nil
		},
	},
}
