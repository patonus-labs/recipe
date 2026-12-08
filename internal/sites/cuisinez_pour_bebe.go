package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// CuisinezPourBebe ports recipe_scrapers.CuisinezPourBebe for
// cuisinez-pour-bebe.fr.
var cuisinezPourBebeScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return cuisinezPourBebeDescription(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return cuisinezPourBebeInstructions(ctx), true, nil
		},
	},
}

func cuisinezPourBebeDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection(".wprm-recipe-summary")
	if container == nil {
		return ""
	}
	spans := container.Find("span")
	out := make([]string, 0, spans.Length())
	spans.Each(func(_ int, span *goquery.Selection) {
		out = append(out, normalize.String(span.Text()))
	})
	return strings.Join(out, "\n")
}

func cuisinezPourBebeInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	items := ctx.DOM.Selections("div.wprm-recipe-instruction-text")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.TrimSpace(item.Text()))
	})
	return strings.Join(out, "\n")
}
