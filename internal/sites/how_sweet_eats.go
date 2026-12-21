package sites

// HowSweetEats registers howsweeteats.com as a supported site. The page
// publishes schema data that the generic pipeline already extracts; no field
// override is needed.
var howSweetEatsScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
