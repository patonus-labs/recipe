package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// LidiasItaly ports recipe_scrapers.LidiasItaly for lidiasitaly.com.
var lidiasItalyScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "LIDIA'S RESTAURANT", true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return lidiasItalyImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return lidiasItalyIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, ".box-directions .recipe-text p"), "\n"), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return normalize.String(Attr(ctx, ".print[data-name]", "data-name")), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, "h3.servings")
		},
	},
}

// lidiasItalyImage extracts the background URL from the inline style and
// mirrors upstream's split/trim of the url(...) fragment.
func lidiasItalyImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	element := ctx.DOM.Selection(".recipe-image")
	if element == nil {
		return ""
	}
	style, ok := element.Attr("style")
	if !ok {
		return ""
	}
	value := style
	if start := strings.LastIndex(style, "url("); start >= 0 {
		value = style[start+len("url("):]
	}
	if end := strings.Index(value, ")"); end >= 0 {
		value = value[:end]
	}
	return strings.Trim(value, " '\"")
}

// lidiasItalyIngredients drops the category rows that upstream filters out by
// class token.
func lidiasItalyIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".box-ingredients ul li")
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		class, _ := item.Attr("class")
		for token := range strings.FieldsSeq(class) {
			if token == "category" {
				return
			}
		}
		out = append(out, normalize.String(item.Text()))
	})
	return out
}
