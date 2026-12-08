package sites

// JennyCanCook ports recipe_scrapers.JennyCanCook.
// Hosts: jennycancook.com
// Implemented fields: host, ingredient_groups
var jennyCanCookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"#zlrecipe-ingredients-list .ingredient-label",
				"#zlrecipe-ingredients-list .ingredient",
			)
		},
	},
}
