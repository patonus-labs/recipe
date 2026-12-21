package sites

// SlowLivingKitchen registers slowlivingkitchen.com as a supported site. The
// page publishes schema Recipe data that the generic pipeline already
// extracts; no field override is needed.
var slowLivingKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
