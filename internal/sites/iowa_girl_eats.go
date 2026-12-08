package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// IowaGirlEats ports recipe_scrapers.IowaGirlEats for iowagirleats.com.
var iowaGirlEatsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[name='author']", "content"), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return iowaGirlEatsInstructions(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".wprm-recipe-ingredient-group h4", ".wprm-recipe-ingredient")
		},
	},
}

func iowaGirlEatsInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	instructions := ctx.DOM.Selections("div.wprm-recipe-instruction-text")
	if instructions == nil {
		return ""
	}
	lines := make([]string, 0, instructions.Length())
	instructions.Each(func(_ int, instruction *goquery.Selection) {
		lines = append(lines, strings.TrimSpace(instruction.Text()))
	})
	return strings.Join(lines, "\n")
}
