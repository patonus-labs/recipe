package sites

// TidyMom ports recipe_scrapers.TidyMom.
// Hosts: tidymom.net
// Implemented fields: host, ingredient_groups
var tidyMomScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients li")
		},
	},
}
