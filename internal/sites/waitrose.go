package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Waitrose ports recipe_scrapers.Waitrose for waitrose.com.
var waitroseScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Waitrose", true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return waitroseIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return waitroseInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return waitroseSiteName(ctx), true, nil
		},
	},
}

func waitroseSiteName(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return "Waitrose"
	}
	logo := ctx.DOM.Selection("div.logo")
	if logo == nil {
		return "Waitrose"
	}
	home := logo.Find("a[href='/']").First()
	if home.Length() == 0 {
		return ""
	}
	return home.Text()
}

func waitroseIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	items := ctx.DOM.Selections("[data-testid='ingredients'] li")
	if items == nil || items.Length() == 0 {
		return nil
	}
	ingredients := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		if item.Text() == "" {
			return
		}
		ingredients = append(ingredients, normalize.String(item.Text()))
	})
	return ingredients
}

func waitroseIsDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func waitroseInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	items := ctx.DOM.Selections("[data-test='method'] li")
	if items == nil || items.Length() == 0 {
		return ""
	}
	lines := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		line := item.Text()
		lower := strings.ToLower(strings.TrimSpace(line))
		if lower == "" || (strings.HasPrefix(lower, "step ") && waitroseIsDigits(lower[5:])) {
			return
		}
		lines = append(lines, normalize.String(line))
	})
	return strings.Join(lines, "\n")
}
