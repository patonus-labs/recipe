package sites

// TheSpruceEats ports recipe_scrapers.TheSpruceEats for thespruceeats.com.
var theSpruceEatsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, "li.structured-ingredients__list-item p"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "p.structured-ingredients__list-heading", "li.structured-ingredients__list-item p")
		},
	},
}
