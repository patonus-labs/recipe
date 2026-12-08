package sites

var loveAndLemonsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			out := []string{}
			if ctx == nil || ctx.DOM == nil {
				return out, true, nil
			}
			values := ctx.DOM.Texts(".wprm-recipe-ingredient")
			if values != nil {
				out = values
			}
			return out, true, nil
		},
	},
}
