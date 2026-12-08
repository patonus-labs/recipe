package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// JamieOliver ports recipe_scrapers.JamieOliver for jamieoliver.com.
// Implemented fields: host, ingredient_groups, ingredients, instructions
var jamieOliverScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, ".ingredients-rich-text p.type-body"), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return jamieOliverInstructions(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".ingredients-rich-text p.type-h5",
				".ingredients-rich-text p.type-body",
			)
		},
	},
}

func jamieOliverInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	headings := ctx.DOM.Selections("h2")
	if headings == nil {
		return ""
	}
	var list *goquery.Selection
	headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		if heading.Text() != "Method" {
			return true
		}
		heading.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			if goquery.NodeName(sibling) == "ol" {
				list = sibling
				return false
			}
			if nested := sibling.Find("ol").First(); nested.Length() > 0 {
				list = nested
				return false
			}
			return true
		})
		return false
	})
	if list == nil {
		return ""
	}
	steps := []string{}
	list.Find("li").Each(func(_ int, step *goquery.Selection) {
		steps = append(steps, normalize.String(step.Text()))
	})
	return strings.Join(steps, "\n")
}
