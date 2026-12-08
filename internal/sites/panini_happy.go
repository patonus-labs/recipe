package sites

import "strings"

// paniniHappyScraper ports recipe_scrapers.PaniniHappy for paninihappy.com.
var paniniHappyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			return paniniHappyImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, "li.ingredient"), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return paniniHappyInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Panini Happy®", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return paniniHappyTitle(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || !ctx.DOM.Has("span.duration") {
				return nil, true, nil
			}
			return Minutes(ctx, "span.duration")
		},
		"yields": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || !ctx.DOM.Has("span.yield") {
				return nil, true, nil
			}
			return Yields(ctx, "span.yield")
		},
	},
}

func paniniHappyTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Text("h1.entry-title")
}

func paniniHappyInstructions(ctx *Context) string {
	lines := Texts(ctx, "li.instruction")
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n")
}

func paniniHappyImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.hrecipe")
	if container == nil {
		return ""
	}
	image := container.Find("img[loading='lazy']").First()
	if image.Length() == 0 {
		return ""
	}
	src, ok := image.Attr("src")
	if !ok {
		return ""
	}
	return src
}
