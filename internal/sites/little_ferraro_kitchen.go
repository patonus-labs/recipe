package sites

// littleFerraroKitchenScraper ports recipe_scrapers.LittleFerraroKitchen.
var littleFerraroKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
