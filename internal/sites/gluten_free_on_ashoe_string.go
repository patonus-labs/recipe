package sites

// GlutenFreeOnAShoeString ports recipe_scrapers.GlutenFreeOnAShoeString for glutenfreeonashoestring.com.
var glutenFreeOnAShoeStringScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
	},
}
