package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// BareFootContessa ports recipe_scrapers.BareFootContessa for
// barefootcontessa.com.
var bareFootContessaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Ina Garten", true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".mb-10 p", ".mb-10 li")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return bareFootContessaIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return bareFootContessaInstructions(ctx), true, nil
		},
	},
}

func bareFootContessaIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	divs := ctx.DOM.Selections("div.mb-10")
	if divs == nil {
		return out
	}
	divs.Each(func(_ int, div *goquery.Selection) {
		list := div.Find("ul.h29").First()
		if list.Length() == 0 {
			return
		}
		list.Find("li").Each(func(_ int, item *goquery.Selection) {
			out = append(out, item.Text())
		})
	})
	return out
}

func bareFootContessaInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	divs := ctx.DOM.Selections("div.bd4.mb-10.EntryPost__text.a-bc-blue")
	if divs == nil {
		return ""
	}
	out := []string{}
	divs.Each(func(_ int, div *goquery.Selection) {
		div.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
			out = append(out, normalize.String(paragraph.Text()))
		})
	})
	return strings.Join(out, "\n")
}
