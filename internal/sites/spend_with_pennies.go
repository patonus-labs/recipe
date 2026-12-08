package sites

// SpendWithPennies ports recipe_scrapers.SpendWithPennies for spendwithpennies.com.
var spendWithPenniesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
