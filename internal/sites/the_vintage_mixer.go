package sites

var theVintageMixerScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Vintage Mixer", true, nil
		},
	},
}
