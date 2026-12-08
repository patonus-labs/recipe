package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Maangchi ports recipe_scrapers.Maangchi for maangchi.com.
var maangchiScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return maangchiIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return maangchiInstructions(ctx), true, nil
		},
	},
}

func maangchiIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	nodes := ctx.DOM.Selections("h2, li")
	inIngredients := false
	var out []string
	nodes.EachWithBreak(func(_ int, node *goquery.Selection) bool {
		switch goquery.NodeName(node) {
		case "h2":
			text := node.Text()
			if strings.Contains(text, "Ingredients") {
				inIngredients = true
				return true
			}
			if strings.TrimSpace(text) == "Directions" {
				return false
			}
		case "li":
			if inIngredients {
				out = append(out, normalize.String(node.Text()))
			}
		}
		return true
	})
	return out
}

func maangchiInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.entry")
	if container == nil {
		return ""
	}
	var out []string
	ols := container.Find("ol")
	ols.Each(func(_ int, ol *goquery.Selection) {
		items := ol.Find("li")
		items.Each(func(_ int, item *goquery.Selection) {
			out = append(out, normalize.String(item.Text()))
		})
	})
	return strings.Join(out, "\n")
}
