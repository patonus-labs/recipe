package sites

// WashingtonPost registers washingtonpost.com as a supported site. The recipe
// pages publish complete schema Recipe data that the generic pipeline already
// extracts; no field override is needed.
var washingtonPostScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
