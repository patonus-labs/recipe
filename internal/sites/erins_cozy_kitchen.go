package sites

// ErinsCozyKitchen ports recipe_scrapers.ErinsCozyKitchen for
// erinscozykitchen.com.
var erinsCozyKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe-ingredients .dr-title", ".recipe-ingredient")
		},
	},
}
