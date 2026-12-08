package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// DobruChutAktualitySK ports recipe_scrapers.DobruChutAktualitySK for
// dobruchut.aktuality.sk.
// Implemented fields: host, ingredient_groups, instructions, keywords
var dobruChutAktualitySKScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"keywords": func(ctx *Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException with None.
			return nil, true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return dobruChutAktualitySKInstructions(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".title-red-small", ".wrap")
		},
	},
}

func dobruChutAktualitySKInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.procedure-list")
	if container == nil {
		return ""
	}
	parts := []string{}
	container.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		if text := strings.TrimSpace(paragraph.Text()); text != "" {
			parts = append(parts, text)
		}
	})
	return strings.Join(parts, "\n")
}
