package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// InGoodFlavor ports recipe_scrapers.InGoodFlavor for ingoodflavor.com.
var inGoodFlavorScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":            inGoodFlavorAuthor,
		"ingredient_groups": inGoodFlavorIngredientGroups,
	},
}

func inGoodFlavorAuthor(ctx *Context) (any, bool, error) {
	signature := ""
	if ctx != nil && ctx.DOM != nil {
		if div := ctx.DOM.Selection("div.text-signature"); div != nil {
			signature = inGoodFlavorStrippedText(ctx, div)
		}
	}
	schemaAuthor := ""
	if ctx != nil && ctx.Schema != nil {
		if author, err := ctx.Schema.Author(); err == nil {
			schemaAuthor = author
		}
	}
	if signature != "" && schemaAuthor != "" {
		return signature + " | " + schemaAuthor, true, nil
	}
	return schemaAuthor, true, nil
}

// inGoodFlavorIngredientGroups only trusts the site grouping when it produced
// more than one group; otherwise it returns all ingredients as one group.
func inGoodFlavorIngredientGroups(ctx *Context) (any, bool, error) {
	value, handled, err := Grouped(ctx, "div.dr-ingredients-list h4", ".dr-ingredient-name")
	if err != nil || !handled {
		return value, handled, err
	}
	groups, ok := value.([]grouping.Group)
	if ok && len(groups) > 1 {
		return groups, handled, nil
	}
	if ctx == nil || ctx.Schema == nil {
		return []grouping.Group{}, handled, nil
	}
	return []grouping.Group{{Ingredients: ctx.Schema.Ingredients()}}, handled, nil
}

// inGoodFlavorStrippedText mirrors BeautifulSoup's get_text(strip=True).
func inGoodFlavorStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
