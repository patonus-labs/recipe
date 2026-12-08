package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// SaboresAjinomoto ports recipe_scrapers.SaboresAjinomoto for
// saboresajinomoto.com.br.
var saboresAjinomotoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": func(ctx *Context) (any, bool, error) {
			return saboresAjinomotoCategory(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients p", ".ingredients li")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return saboresAjinomotoIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(saboresAjinomotoInstructions(ctx), "\n"), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Sabores Ajinomoto", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, true, nil
			}
			title, err := ctx.Schema.Title()
			if err != nil {
				return nil, true, err
			}
			return saboresAjinomotoCapitalize(title), true, nil
		},
	},
}

// saboresAjinomotoCapitalize ports Python's str.capitalize: the first rune is
// uppercased and the rest is lowercased.
func saboresAjinomotoCapitalize(value string) string {
	if value == "" {
		return ""
	}
	runes := []rune(strings.ToLower(value))
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// saboresAjinomotoCategory returns the second breadcrumb item, including the
// raw text formatting upstream leaves untouched.
func saboresAjinomotoCategory(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	breadcrumbs := ctx.DOM.Selections("ul.bread_crumb")
	if breadcrumbs == nil {
		return ""
	}
	items := breadcrumbs.First().Find("li")
	if items.Length() < 2 {
		return ""
	}
	return items.Eq(1).Text()
}

func saboresAjinomotoIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	sections := ctx.DOM.Selections("div.ingredients")
	if sections == nil {
		return out
	}
	items := sections.First().Find("li")
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func saboresAjinomotoInstructions(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	sections := ctx.DOM.Selections("div.steps")
	if sections == nil {
		return out
	}
	items := sections.First().Find("li")
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}
