package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// DrizzleAndDip ports recipe_scrapers.DrizzleAndDip for drizzleanddip.com.
var drizzleAndDipScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return drizzleAndDipIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return drizzleAndDipInstructions(ctx), true, nil
		},
	},
}

func drizzleAndDipIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	items := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if items == nil {
		return nil
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		var parts []string
		for _, class := range []string{
			"wprm-recipe-ingredient-amount",
			"wprm-recipe-ingredient-unit",
			"wprm-recipe-ingredient-name",
			"wprm-recipe-ingredient-notes",
		} {
			part := item.Find("." + class).First()
			if part.Length() == 0 {
				continue
			}
			if text := drizzleAndDipStrippedText(part); text != "" {
				parts = append(parts, text)
			}
		}
		out = append(out, normalize.String(strings.Join(parts, " ")))
	})
	return out
}

func drizzleAndDipInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := ctx.DOM.Selections("div.wprm-recipe-instruction-text")
	if steps == nil {
		return ""
	}
	parts := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		parts = append(parts, normalize.String(step.Text()))
	})
	return strings.Join(parts, "\n")
}

// drizzleAndDipStrippedText mirrors BeautifulSoup.get_text(strip=True): every
// text node is stripped and the pieces are concatenated without a separator.
func drizzleAndDipStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var parts []string
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		node.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				if text := strings.TrimSpace(child.Text()); text != "" {
					parts = append(parts, text)
				}
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return strings.Join(parts, "")
}
