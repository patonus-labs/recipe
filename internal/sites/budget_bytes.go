package sites

// budgetBytesScraper ports recipe_scrapers.BudgetBytes.
var budgetBytesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
