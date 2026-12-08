package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ProjectGezond ports recipe_scrapers.ProjectGezond for projectgezond.nl.
var projectGezondScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Project Gezond", true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return projectGezondCategory(ctx), true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException with None.
			return nil, true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return projectGezondNutrients(ctx), true, nil
		},
		"ratings": func(ctx *Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException with None.
			return nil, true, nil
		},
	},
}

// projectGezondCategory reads the pageCategory array from the first data layer
// script on the page.
func projectGezondCategory(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	const marker = `"pageCategory":[`
	var categoryText string
	found := false
	ctx.DOM.Selections("script").EachWithBreak(func(_ int, script *goquery.Selection) bool {
		text := script.Text()
		if strings.Contains(text, "var dataLayer_content =") {
			categoryText = text
			found = true
			return false
		}
		return true
	})
	if !found {
		return nil
	}

	start := strings.Index(categoryText, marker)
	if start < 0 {
		return nil
	}
	start += len(marker)
	end := strings.Index(categoryText[start:], "]")
	if end < 0 {
		return nil
	}
	categories := strings.Trim(categoryText[start:start+end], `"`)
	return strings.Split(categories, `","`)
}

func projectGezondNutrients(ctx *Context) map[string]string {
	out := map[string]string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("details.nutritions div.nutrition").Each(func(_ int, element *goquery.Selection) {
		definedTerm := element.Find("dt").First()
		if definedTerm.Length() == 0 {
			return
		}
		key, _ := element.Attr("itemprop")
		out[key] = projectGezondText(ctx, definedTerm)
	})
	return out
}

// projectGezondText mirrors BeautifulSoup get_text(strip=True): each text node
// is trimmed and the results are concatenated without a separator.
func projectGezondText(ctx *Context, selection *goquery.Selection) string {
	if ctx == nil || ctx.DOM == nil || selection == nil {
		return ""
	}
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return strings.TrimSpace(builder.String())
}
