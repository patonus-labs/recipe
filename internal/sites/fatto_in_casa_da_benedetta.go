package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// FattoInCasaDaBenedetta ports recipe_scrapers.FattoInCasaDaBenedetta.
var fattoInCasaDaBenedettaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": func(ctx *Context) (any, bool, error) {
			return fattoInCasaDaBenedettaEquipment(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return fattoInCasaDaBenedettaInstructions(ctx), true, nil
		},
	},
}

func fattoInCasaDaBenedettaInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := []string{}
	ctx.DOM.Selections("div.step").Each(func(_ int, step *goquery.Selection) {
		if text := normalize.String(step.Text()); text != "" {
			steps = append(steps, text)
		}
	})
	return strings.Join(steps, "\n")
}

func fattoInCasaDaBenedettaEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections("p.name")
	if items == nil {
		return out
	}
	seen := map[string]bool{}
	items.Each(func(_ int, item *goquery.Selection) {
		// Upstream deduplicates the raw get_text() values without normalizing.
		value := item.Text()
		if seen[value] {
			return
		}
		seen[value] = true
		out = append(out, value)
	})
	return out
}
