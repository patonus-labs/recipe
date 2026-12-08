package sites

// AFlavorJournal ports recipe_scrapers.aflavorjournal for aflavorjournal.com.
var aFlavorJournalScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
