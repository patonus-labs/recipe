package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// RosannaPansino ports recipe_scrapers.RosannaPansino for rosannapansino.com.
var rosannaPansinoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return rosannaPansinoDescription(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return rosannaPansinoIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(rosannaPansinoInstructions(ctx), "\n"), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return normalize.String(Attr(ctx, "meta[property='og:title']", "content")), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}

func rosannaPansinoIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	container := ctx.DOM.Selection("div.recipe-left")
	if container == nil {
		return out
	}
	var marker *goquery.Selection
	container.Find("em").EachWithBreak(func(_ int, element *goquery.Selection) bool {
		if element.Text() == "Ingredients" {
			marker = element
			return false
		}
		return true
	})
	if marker == nil {
		return out
	}
	list := marker.NextAllFiltered("ul").First()
	if list.Length() == 0 {
		return out
	}
	items := list.Find("li")
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func rosannaPansinoInstructions(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	container := ctx.DOM.Selection("div.recipe-right")
	if container == nil {
		return out
	}
	list := container.Find("ol").First()
	if list.Length() == 0 {
		return out
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func rosannaPansinoDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.recipe-main-image-caption")
	if container == nil {
		return ""
	}
	paragraphs := container.Find("p")
	out := make([]string, 0, paragraphs.Length())
	paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
		out = append(out, normalize.String(paragraph.Text()))
	})
	return strings.Join(out, "\n")
}
