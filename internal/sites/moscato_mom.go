package sites

// MoscatoMom ports recipe_scrapers.MoscatoMom.
// Hosts: moscatomom.com
// Implemented fields: host, ingredient_groups
var moscatoMomScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients li")
		},
	},
}
