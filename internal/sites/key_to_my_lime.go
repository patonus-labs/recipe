package sites

// KeyToMyLime ports recipe_scrapers.KeyToMyLime.
// Hosts: keytomylime.com
// Implemented fields: host, ingredient_groups
var keyToMyLimeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h3", ".mv-create-ingredients ul li")
		},
	},
}
