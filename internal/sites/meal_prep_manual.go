package sites

// MealPrepManual ports recipe_scrapers.MealPrepManual for mealprepmanual.com.
var mealPrepManualScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
