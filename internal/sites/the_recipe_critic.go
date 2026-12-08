package sites

var theRecipeCriticScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "The Recipe Critic", true, nil
		},
	},
}
