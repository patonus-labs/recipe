package sites

var mobKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "div.RecipeHero__detailsContainer h3"), true, nil
		},
	},
}
