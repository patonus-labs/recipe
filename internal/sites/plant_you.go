package sites

// PlantYou ports recipe_scrapers.plantyou for plantyou.com.
var plantYouScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
