package sites

// LoveAndOliveOil registers loveandoliveoil.com as a supported site. The page
// publishes schema data that the generic pipeline already extracts; no field
// override is needed.
var loveAndOliveOilScraper = &Scraper{
	Fields: map[string]FieldFunc{},
}
