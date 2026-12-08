package sites

var headbangersKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.OpenGraph == nil {
				return nil, false, nil
			}
			name, err := ctx.OpenGraph.SiteName()
			if err != nil {
				return nil, false, nil
			}
			return name, true, nil
		},
	},
}
