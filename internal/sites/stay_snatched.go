package sites

import (
	"errors"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const staySnatchedAuthorClass = "wprm-recipe-block-container wprm-recipe-block-container-columns wprm-block-text-normal wprm-recipe-author-container"

// StaySnatched ports recipe_scrapers.StaySnatched.
var staySnatchedScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "Unknown", true, nil
			}
			author := staySnatchedAuthorContainer(ctx)
			if author == nil {
				return "Unknown", true, nil
			}
			link := author.Find("a").First()
			if link.Length() == 0 {
				return nil, true, errors.New("staysnatched: author link not found")
			}
			return link.Text(), true, nil
		},
		"equipment": Equipment,
	},
}

// staySnatchedAuthorContainer mirrors BeautifulSoup's find with a multi-word
// class_ string: the element's complete class list must match, in order.
func staySnatchedAuthorContainer(ctx *Context) *goquery.Selection {
	var found *goquery.Selection
	ctx.DOM.Selections("div").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		classes, _ := candidate.Attr("class")
		if strings.Join(strings.Fields(classes), " ") != staySnatchedAuthorClass {
			return true
		}
		found = candidate
		return false
	})
	return found
}
