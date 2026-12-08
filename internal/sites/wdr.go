package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// WDR ports recipe_scrapers.WDR for www1.wdr.de.
var wDRScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[name='Description']", "content"), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return wdrImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return wdrIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return wdrInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "WDR", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:title']", "content"), true, nil
		},
	},
}

func wdrImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	picture := ctx.DOM.Selection("picture")
	if picture == nil {
		return ""
	}
	source := picture.Find("source").First()
	if source.Length() == 0 {
		source = picture.NextAllFiltered("source").First()
	}
	if source.Length() == 0 {
		return ""
	}
	srcset, _ := source.Attr("srcset")
	if srcset == "" {
		return ""
	}
	return "https://www1.wdr.de" + srcset
}

// wdrIngredients collects every list item between a "Zutaten" heading and the
// next heading, repeating for each matching heading.
func wdrIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	headers := ctx.DOM.Selections("h2")
	if headers == nil {
		return out
	}
	headers.Each(func(_ int, header *goquery.Selection) {
		if !strings.HasPrefix(header.Text(), "Zutaten") {
			return
		}
		header.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			if goquery.NodeName(sibling) == "h2" {
				return false
			}
			items := sibling.Find("li")
			items.Each(func(_ int, item *goquery.Selection) {
				out = append(out, normalize.String(item.Text()))
			})
			return true
		})
	})
	return out
}

// wdrInstructions combines the list items of the first element after the
// "Zubereitung" heading with every following paragraph sibling.
func wdrInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	var header *goquery.Selection
	ctx.DOM.Selections("h2").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if candidate.Text() == "Zubereitung" {
			header = candidate
			return false
		}
		return true
	})
	if header == nil {
		return ""
	}

	lines := []string{}
	next := header.NextAll().First()
	if next.Length() > 0 {
		next.Find("li").Each(func(_ int, item *goquery.Selection) {
			lines = append(lines, normalize.String(item.Text()))
		})
	}
	header.NextAllFiltered("p").Each(func(_ int, paragraph *goquery.Selection) {
		lines = append(lines, normalize.String(paragraph.Text()))
	})
	return strings.Join(lines, "\n")
}
