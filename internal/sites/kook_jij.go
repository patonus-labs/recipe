package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// KookJij ports recipe_scrapers.KookJij for kookjij.nl.
var kookJijScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": func(ctx *Context) (any, bool, error) {
			return kookJijCategory(ctx), true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			return kookJijCuisine(ctx), true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return kookJijEquipment(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, `.checkbox span[itemprop="ingredients"]`), true, nil
		},
		// Upstream only reads lowercase aggregateRating; this site's microdata
		// uses capital AggregateRating, so ratings are unavailable.
		"ratings": func(ctx *Context) (any, bool, error) {
			return nil, true, errors.New("kookjij: ratings not available")
		},
		"ratings_count": func(ctx *Context) (any, bool, error) {
			return nil, true, errors.New("kookjij: ratings count not available")
		},
	},
}

func kookJijCategory(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	links := ctx.DOM.Selections(`.categories li[itemprop="recipeCategory"] a`)
	if links == nil {
		return ""
	}
	categories := make([]string, 0, links.Length())
	links.Each(func(_ int, link *goquery.Selection) {
		categories = append(categories, kookJijStrippedText(ctx, link))
	})
	return strings.Join(categories, ", ")
}

func kookJijCuisine(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	elements := ctx.DOM.Selections(`.row [itemprop="recipeCuisine"]`)
	if elements == nil {
		return nil
	}
	// The Go HTML parser places some non-row meta tags differently than
	// BeautifulSoup, so skip matches without text, as upstream's selected
	// element always has cuisine text.
	var cuisine string
	elements.EachWithBreak(func(_ int, element *goquery.Selection) bool {
		text := kookJijStrippedText(ctx, element)
		if text == "" {
			return true
		}
		cuisine = text
		return false
	})
	if cuisine == "" {
		return nil
	}
	return cuisine
}

func kookJijEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	labels := ctx.DOM.Selections(".recipe-accessoires .checkbox label") //nolint:misspell // Dutch class name
	if labels == nil {
		return out
	}
	labels.Each(func(_ int, label *goquery.Selection) {
		out = append(out, kookJijStrippedText(ctx, label))
	})
	return out
}

// kookJijStrippedText mirrors BeautifulSoup's get_text(strip=True) by trimming
// each text node before concatenating it.
func kookJijStrippedText(ctx *Context, selection *goquery.Selection) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
