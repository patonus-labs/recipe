package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// PickUpLimes ports recipe_scrapers.PickUpLimes for pickuplimes.com.
// Implemented fields: host, ingredient_groups, ingredients, instructions
var pickUpLimesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return pickUpLimesIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return pickUpLimesIngredientGroups(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return strings.Join(Texts(ctx, ".direction"), "\n"), true, nil
		},
	},
}

func pickUpLimesIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections("div.ingredient-container")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		out = append(out, pickUpLimesSeparatedText(ctx, element))
	})
	return out
}

func pickUpLimesIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return []grouping.Group{{Ingredients: pickUpLimesIngredients(ctx)}}
	}
	elements := ctx.DOM.Selections("h3.pt-3, div.ingredient-container")
	if elements == nil {
		return []grouping.Group{{Ingredients: pickUpLimesIngredients(ctx)}}
	}
	purpose := ""
	current := []string{}
	flush := func() {
		if len(current) == 0 {
			return
		}
		groups = append(groups, grouping.Group{
			Ingredients: current,
			Purpose:     purpose,
		})
		current = []string{}
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		switch goquery.NodeName(element) {
		case "h3":
			flush()
			purpose = pickUpLimesStrippedText(ctx, element)
		case "div":
			current = append(current, pickUpLimesSeparatedText(ctx, element))
		}
	})
	flush()
	if len(groups) == 0 {
		return []grouping.Group{{Ingredients: pickUpLimesIngredients(ctx)}}
	}
	return groups
}

// pickUpLimesSeparatedText mirrors BeautifulSoup's
// get_text(separator=" ", strip=True).
func pickUpLimesSeparatedText(ctx *Context, element *goquery.Selection) string {
	parts := []string{}
	for _, node := range ctx.DOM.TextNodes(element) {
		if node = strings.TrimSpace(node); node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}

// pickUpLimesStrippedText mirrors BeautifulSoup's get_text(strip=True)
// without a separator.
func pickUpLimesStrippedText(ctx *Context, element *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(element) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return builder.String()
}
