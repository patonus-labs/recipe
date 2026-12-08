package sites

// AndyCooks ports recipe_scrapers.AndyCooks.
// Hosts: andy-cooks.com
// Implemented fields: host, ingredient_groups
var andyCooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".rk_ingredients .rk_group_heading", ".rk_ingredients ul li")
		},
	},
}
