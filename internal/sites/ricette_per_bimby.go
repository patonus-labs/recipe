package sites

// RicettePerBimby ports recipe_scrapers.RicettePerBimby.
// Hosts: ricetteperbimby.it
// Implemented fields: host, ingredient_groups
var ricettePerBimbyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".ricetta-ingredienti .label",
				".ricetta-ingredienti .ingrediente",
			)
		},
	},
}
