package sites

import "github.com/patonus-labs/recipe/internal/normalize"

var przepisyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": przepisyIngredients,
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Przepisy.pl", true, nil
		},
		"yields": przepisyYields,
	},
}

func przepisyIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []string{}, true, nil
	}
	values := ctx.DOM.Texts("span.text-bg-white")
	out := make([]string, 0, len(values)/2)
	for i := 0; i+1 < len(values); i += 2 {
		out = append(out, normalize.String(values[i])+" "+normalize.String(values[i+1]))
	}
	return out, true, nil
}

func przepisyYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	text := ctx.DOM.Text("div.person-count")
	if text == "" {
		return nil, true, nil
	}
	value, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}
