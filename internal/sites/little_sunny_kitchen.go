package sites

// LittleSunnyKitchen ports recipe_scrapers.LittleSunnyKitchen for littlesunnykitchen.com.
var littleSunnyKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
