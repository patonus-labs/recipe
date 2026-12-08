package sites

// TastesBetterFromScratch ports recipe_scrapers.tastesbetterfromscratch for tastesbetterfromscratch.com.
var tastesBetterFromScratchScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
