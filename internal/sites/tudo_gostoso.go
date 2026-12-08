package sites

// TudoGostoso ports recipe_scrapers.TudoGostoso for tudogostoso.com.br.
var tudoGostosoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe-ingredients-subtitle", ".recipe-ingredients-item")
		},
	},
}
