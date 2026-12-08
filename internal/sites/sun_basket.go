package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// SunBasket ports recipe_scrapers.SunBasket for sunbasket.com.
var sunBasketScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": sunBasketInstructions,
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return "", true, nil
			}
			author, err := ctx.Schema.Author()
			if err != nil {
				return nil, true, err
			}
			return author, true, nil
		},
	},
}

func sunBasketInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	if ctx.DOM == nil {
		return nil, true, nil
	}
	container := ctx.DOM.Selection("div.instructions-container")
	if container == nil {
		return "", true, nil
	}
	steps := container.Find("div.step")
	out := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		number := step.Find(".step-number").First()
		if number.Length() == 0 {
			return
		}
		name := step.Find(".step-header").First()
		description := step.Find(".instruction-description").First()
		out = append(out,
			normalize.String(number.Text())+": "+
				normalize.String(name.Text())+" - "+
				normalize.String(description.Text()))
	})
	if len(out) == 0 {
		return nil, true, nil
	}
	return strings.Join(out, "\n"), true, nil
}
