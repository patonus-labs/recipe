package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// RickBayless ports recipe_scrapers.RickBayless for rickbayless.com.
var rickBaylessScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Rick Bayless", true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return rickBaylessDescription(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return rickBaylessIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return rickBaylessInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Rick Bayless", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return rickBaylessTitle(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": rickBaylessYields,
	},
}

// rickBaylessStrippedText mirrors get_text(strip=True): every descendant text
// node is trimmed and concatenated without separators.
func rickBaylessStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var b strings.Builder
	for _, value := range rickBaylessTextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}

// rickBaylessTextNodes collects descendant text nodes in document order.
func rickBaylessTextNodes(selection *goquery.Selection) []string {
	if selection == nil {
		return nil
	}
	var out []string
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				out = append(out, child.Text())
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return out
}

func rickBaylessTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	header := ctx.DOM.Selection("div.page-header")
	if header == nil {
		return ""
	}
	title := header.Find("h1").First()
	if title.Length() == 0 {
		return ""
	}
	return rickBaylessStrippedText(title)
}

func rickBaylessDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	description := ctx.DOM.Selection("div.recipe-description")
	if description == nil {
		return ""
	}
	return rickBaylessStrippedText(description)
}

func rickBaylessIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection("div.recipe-ingredients")
	if container == nil {
		return nil
	}
	items := container.Find(`li[itemprop="ingredients"]`)
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.Join(strings.Fields(item.Text()), " "))
	})
	return out
}

func rickBaylessInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.recipe-instructions")
	if container == nil {
		return ""
	}
	lines := []string{}
	container.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		text := paragraph.Text()
		if strings.TrimSpace(text) == "" {
			return
		}
		lines = append(lines, strings.TrimSpace(text))
	})
	return strings.Join(lines, "\n")
}

func rickBaylessYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	servings := ctx.DOM.Selection("div.recipe-servings")
	if servings == nil {
		return nil, true, nil
	}
	text := strings.TrimSpace(strings.ReplaceAll(rickBaylessStrippedText(servings), "Servings:", ""))
	if text == "" {
		return nil, true, nil
	}
	value, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}
