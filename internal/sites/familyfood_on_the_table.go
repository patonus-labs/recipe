package sites

// FamilyfoodOnTheTable ports recipe_scrapers.FamilyfoodOnTheTable.
// Hosts: familyfoodonthetable.com
// Implemented fields: host, ingredient_groups
var familyfoodOnTheTableScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "h3", ".mv-create-ingredients li")
		},
	},
}
