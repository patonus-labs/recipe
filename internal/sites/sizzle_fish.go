package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// SizzleFish ports recipe_scrapers.SizzleFish for sizzlefish.com.
var sizzleFishScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":          sizzleFishCategory,
		"description":       sizzleFishDescription,
		"ingredient_groups": sizzleFishIngredientGroups,
	},
}

// sizzleFishDescription reads the first tag after div.rk_description, which
// is the inner heading in practice, mirroring BeautifulSoup.find_next().
func sizzleFishDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	description := ctx.DOM.Selection("div.rk_description")
	if description == nil {
		return "", true, nil
	}
	next := sizzleFishNextTag(description)
	if next == nil {
		return "", true, nil
	}
	return sizzleFishStrippedText(ctx, next), true, nil
}

func sizzleFishCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	category, err := ctx.Schema.Category()
	if err != nil {
		return nil, true, err
	}
	return normalize.String(category), true, nil
}

func sizzleFishIngredientGroups(ctx *Context) (any, bool, error) {
	return Grouped(ctx, ".rk_group_heading", ".rk_ingredients li")
}

// sizzleFishNextTag mirrors BeautifulSoup's find_next(): the first element in
// document order after the given element, including its descendants.
func sizzleFishNextTag(selection *goquery.Selection) *goquery.Selection {
	if descendant := selection.Find("*").First(); descendant.Length() > 0 {
		return descendant
	}
	for current := selection; current != nil && current.Length() > 0; current = current.Parent() {
		var found *goquery.Selection
		current.NextAll().EachWithBreak(func(_ int, sibling *goquery.Selection) bool {
			found = sibling
			return false
		})
		if found != nil {
			return found
		}
	}
	return nil
}

// sizzleFishStrippedText mirrors BeautifulSoup's get_text(strip=True).
func sizzleFishStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
