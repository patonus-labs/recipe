package sites

var eatLiveRunScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Eat, Live, Run", true, nil
		},
	},
}
