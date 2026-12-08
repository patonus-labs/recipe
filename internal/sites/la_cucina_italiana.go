package sites

var laCucinaItalianaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "La Cucina Italiana", true, nil
		},
	},
}
