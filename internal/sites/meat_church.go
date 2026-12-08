package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// MeatChurch ports recipe_scrapers.MeatChurch for meatchurch.com.
var meatChurchScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Meat Church", true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return meatChurchIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return meatChurchInstructions(ctx), true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "Meat Church", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			meta := ctx.DOM.Selection(`meta[property="og:title"]`)
			if meta == nil {
				return "", true, nil
			}
			content, _ := meta.Attr("content")
			return content, true, nil
		},
		"total_time": func(*Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException with None.
			return nil, true, nil
		},
		"yields": func(*Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException with None.
			return nil, true, nil
		},
	},
}

func meatChurchIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	article := ctx.DOM.Selection("div.article__content")
	if article == nil {
		return out
	}
	article.Find("ul").Each(func(_ int, list *goquery.Selection) {
		list.Find("li").Each(func(_ int, item *goquery.Selection) {
			if text := normalize.String(item.Text()); text != "" {
				out = append(out, text)
			}
		})
	})
	return out
}

func meatChurchInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	article := ctx.DOM.Selection("div.article__content")
	if article == nil {
		return ""
	}
	lists := article.Find("ul")
	if lists.Length() == 0 {
		return ""
	}
	last := lists.Eq(lists.Length() - 1)
	steps := []string{}
	for sibling := last.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		if goquery.NodeName(sibling) != "p" {
			continue
		}
		if text := normalize.String(sibling.Text()); text != "" {
			steps = append(steps, text)
		}
	}
	return strings.Join(steps, "\n")
}
