package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// ZauberTopf ports recipe_scrapers.ZauberTopf for zaubertopf.de.
var zauberTopfScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients":  zauberTopfIngredients,
		"instructions": zauberTopfInstructions,
	},
}

func zauberTopfIngredients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	ul := zauberTopfNextElement(ctx, "Die Zutaten", "ul")
	if ul == nil {
		return nil, true, nil
	}
	items := ul.Find("li")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		if item.Text() != "" {
			out = append(out, normalize.String(item.Text()))
		}
	})
	return out, true, nil
}

func zauberTopfInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	ol := zauberTopfNextElement(ctx, "Die Zubereitung", "ol")
	if ol == nil {
		return nil, true, nil
	}
	items := ol.Find("li")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		if item.Text() != "" {
			out = append(out, item.Text())
		}
	})
	return strings.Join(out, "\n"), true, nil
}

func zauberTopfNextElement(ctx *Context, heading, tag string) *goquery.Selection {
	nodes := ctx.DOM.Selections("h2, " + tag)
	found := false
	var result *goquery.Selection
	nodes.EachWithBreak(func(_ int, node *goquery.Selection) bool {
		switch goquery.NodeName(node) {
		case "h2":
			if !found && strings.Contains(node.Text(), heading) {
				found = true
			}
		case tag:
			if found {
				result = node
				return false
			}
		}
		return true
	})
	return result
}
