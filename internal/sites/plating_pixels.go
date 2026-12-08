package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// PlatingPixels ports recipe_scrapers.PlatingPixels for platingpixels.com.
var platingPixelsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":            platingPixelsAuthor,
		"ingredient_groups": platingPixelsIngredientGroups,
	},
}

// platingPixelsAuthor reads the text node after <strong>Author:</strong> and
// falls back to the site name.
func platingPixelsAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "Plating Pixels", true, nil
	}
	var authorTag *goquery.Selection
	strongs := ctx.DOM.Selections("strong")
	if strongs != nil {
		strongs.EachWithBreak(func(_ int, strong *goquery.Selection) bool {
			if strong.Text() == "Author:" {
				authorTag = strong
				return false
			}
			return true
		})
	}
	if authorTag != nil {
		if node := authorTag.Get(0); node != nil {
			if next := node.NextSibling; next != nil && next.Type == html.TextNode {
				return strings.TrimSpace(next.Data), true, nil
			}
		}
	}
	return "Plating Pixels", true, nil
}

func platingPixelsIngredientGroups(ctx *Context) (any, bool, error) {
	return Grouped(ctx, "h4.wprm-recipe-ingredient-group-name", "li.wprm-recipe-ingredient")
}
