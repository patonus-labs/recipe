package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// KiddoKitchen ports recipe_scrapers.KiddoKitchen for kiddokitchen.se.
var kiddoKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": kiddoKitchenIngredientGroups,
	},
}

// kiddoKitchenIngredientGroups ports the site's conditional grouping: only use
// the heading/element grouping when at least two headings are followed by a
// list; otherwise return one group with every ingredient.
func kiddoKitchenIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil || ctx.Schema == nil || !ctx.Schema.Available() {
		return nil, false, nil
	}
	if kiddoKitchenHeadingCount(ctx) < 2 {
		return []grouping.Group{{Ingredients: ctx.Schema.Ingredients()}}, true, nil
	}
	return Grouped(ctx, "h3.text-2xl.font-semibold.mb-2", "ul li")
}

// kiddoKitchenHeadingCount counts matching headings with a <ul> later in the
// document, mirroring BeautifulSoup's find_next("ul") check.
func kiddoKitchenHeadingCount(ctx *Context) int {
	elements := ctx.DOM.Selections("*")
	headings := ctx.DOM.Selections("h3.text-2xl.font-semibold.mb-2")
	if elements == nil || headings == nil {
		return 0
	}
	wanted := make(map[any]bool, headings.Length())
	headings.Each(func(_ int, heading *goquery.Selection) {
		wanted[heading.Get(0)] = true
	})
	count := 0
	seenList := false
	for i := elements.Length() - 1; i >= 0; i-- {
		element := elements.Eq(i)
		if goquery.NodeName(element) == "ul" {
			seenList = true
			continue
		}
		if seenList && wanted[element.Get(0)] {
			count++
		}
	}
	return count
}
