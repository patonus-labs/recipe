package sites

// JournalDesFemmes ports recipe_scrapers.JournalDesFemmes for
// cuisine.journaldesfemmes.fr.
var journalDesFemmesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".app_recipe_ing_category", ".app_recipe_ing_item")
		},
	},
}
