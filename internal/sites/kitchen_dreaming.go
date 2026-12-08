package sites

// KitchenDreaming ports recipe_scrapers.KitchenDreaming.
// Hosts: kitchendreaming.com
// Implemented fields: host, ingredient_groups
var kitchenDreamingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".wprm-recipe-ingredient-group-name", ".wprm-recipe-ingredient")
		},
	},
}
