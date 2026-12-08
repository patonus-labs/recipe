package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// EggsCa ports recipe_scrapers.EggsCa for eggs.ca.
var eggsCaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":            eggsCaAuthor,
		"ingredient_groups": eggsCaIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return eggsCaIngredients(ctx), true, nil
		},
	},
}

func eggsCaAuthor(ctx *Context) (any, bool, error) {
	return "Eggs.ca", true, nil
}

func eggsCaIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	items := ctx.DOM.Selections(".ingredients__sections .ingredient, .ingredients__wrap--simple .ingredient")
	return eggsCaParseIngredients(ctx, items)
}

// eggsCaParseIngredients joins each ingredient's amount and name with a space,
// mirroring the upstream list comprehension.
func eggsCaParseIngredients(ctx *Context, items *goquery.Selection) []string {
	out := []string{}
	if items == nil {
		return out
	}
	items.Each(func(_ int, item *goquery.Selection) {
		parts := item.Find(".ingredient__amount, .ingredient__ingredient")
		texts := make([]string, 0, parts.Length())
		parts.Each(func(_ int, part *goquery.Selection) {
			texts = append(texts, eggsCaStrippedText(ctx, part))
		})
		out = append(out, strings.Join(texts, " "))
	})
	return out
}

func eggsCaIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	sections := ctx.DOM.Selections(".ingredients__sections .ingredients__section")
	if sections != nil && sections.Length() > 0 {
		groups := make([]grouping.Group, 0, sections.Length())
		sections.Each(func(_ int, section *goquery.Selection) {
			purpose := ""
			if heading := section.Find(".ingredients__sectionHeading").First(); heading.Length() > 0 {
				purpose = normalize.String(heading.Text())
			}
			groups = append(groups, grouping.Group{
				Ingredients: eggsCaParseIngredients(ctx, section.Find(".ingredient")),
				Purpose:     purpose,
			})
		})
		return groups, true, nil
	}
	return []grouping.Group{{Ingredients: eggsCaIngredients(ctx)}}, true, nil
}

// eggsCaStrippedText mirrors BeautifulSoup's get_text(strip=True).
func eggsCaStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}
