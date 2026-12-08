package sites

import (
	"github.com/patonus-labs/recipe/internal/normalize"
)

// IG ports recipe_scrapers.IG for receitas.ig.com.br.
var iGScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return igAuthor(ctx), true, nil
		},
		"yields": igYields,
		"instructions": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "div.box-preparo"), true, nil
		},
	},
}

func igAuthor(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	nav := ctx.DOM.Selection("nav.nav-mais-receitas")
	if nav == nil {
		return ""
	}
	first := nav.Find("li.first").First()
	if first.Length() == 0 {
		return ""
	}
	link := first.Find("a").First()
	if link.Length() == 0 {
		return ""
	}
	return link.Text()
}

func igYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection("div.box-info-rendimento")
	if container == nil {
		return nil, true, nil
	}
	value := container.Find("span.valor").First()
	if value.Length() == 0 {
		return nil, true, nil
	}
	yield, err := normalize.Yields(normalize.String(value.Text()))
	if err != nil {
		return nil, true, err
	}
	return yield, true, nil
}
