package sites

// TudoReceitas ports recipe_scrapers.TudoReceitas.
// Hosts: tudoreceitas.com
// Implemented fields: host, ingredient_groups
var tudoReceitasScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".ingredientes .ingrediente.titulo", //nolint:misspell // Spanish CSS selector
				".ingredientes .ingrediente:not(.titulo)", //nolint:misspell // Spanish CSS selector
			)
		},
	},
}
