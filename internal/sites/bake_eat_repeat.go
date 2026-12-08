package sites

// BakeEatRepeat ports recipe_scrapers.BakeEatRepeat.
// Hosts: bake-eat-repeat.com
// Implemented fields: host, ingredient_groups
var bakeEatRepeatScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mv-create-ingredients h4", ".mv-create-ingredients li")
		},
	},
}
