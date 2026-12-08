package sites

var bestRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"language": func(ctx *Context) (any, bool, error) {
			return "en-AU", true, nil
		},
	},
}
