package sites

import (
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// NinjaTestKitchen ports recipe_scrapers.NinjaTestKitchen for
// ninjatestkitchen.eu.
// Implemented fields: author, equipment, host, ingredient_groups, ingredients,
// instructions, keywords
var ninjaTestKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "Ninja Test Kitchen", true, nil
		},
		"equipment": func(ctx *Context) (any, bool, error) {
			return ninjaTestKitchenEquipment(ctx), true, nil
		},
		"ingredient_groups": ninjaTestKitchenIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return ninjaTestKitchenIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return ninjaTestKitchenInstructions(ctx), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return ninjaTestKitchenKeywords(ctx), true, nil
		},
	},
}

func ninjaTestKitchenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	group := ctx.DOM.Selection(`div.single-ingredients__group[data-unit="imperial"]`)
	if group == nil {
		return out
	}
	group.Find("div.single-ingredients__item").Each(func(_ int, item *goquery.Selection) {
		ul := item.Find("ul.single-ingredients__list").First()
		if ul.Length() == 0 {
			return
		}
		ul.Find("li").Each(func(_ int, li *goquery.Selection) {
			text := ninjaTestKitchenStrippedText(li)
			quantity := li.Find("span.font-weight-semi-bold").First()
			if quantity.Length() == 0 {
				out = append(out, text)
				return
			}
			quantityText := ninjaTestKitchenStrippedText(quantity)
			ingredientText := strings.TrimSpace(strings.Replace(text, quantityText, "", 1))
			out = append(out, quantityText+" "+ingredientText)
		})
	})
	return out
}

func ninjaTestKitchenIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return []grouping.Group{}, true, nil
	}
	group := ctx.DOM.Selection(`div.single-ingredients__group[data-unit="imperial"]`)
	if group == nil {
		return []grouping.Group{}, true, nil
	}
	ingredients := ctx.Ingredients
	if ingredients == nil {
		ingredients = ninjaTestKitchenIngredients(ctx)
	}
	markup, err := goquery.OuterHtml(group)
	if err != nil {
		return nil, true, err
	}
	groups, err := grouping.WithSelectors(
		ingredients,
		[]byte(markup),
		"div.single-ingredients__item > h4.single-ingredients__title",
		"div.single-ingredients__item ul.single-ingredients__list li",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

func ninjaTestKitchenInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	methodList := ctx.DOM.Selection("ul.single-method__method")
	if methodList == nil {
		return ""
	}
	out := []string{}
	methodList.Find("li").Each(func(_ int, li *goquery.Selection) {
		step := li.Find("p").First()
		if step.Length() == 0 {
			return
		}
		text := ninjaTestKitchenRawText(step)
		parts := strings.SplitN(text, ". ", 2)
		if len(parts) == 2 && ninjaTestKitchenAllDigits(parts[0]) {
			text = parts[1]
		}
		out = append(out, text)
	})
	return strings.Join(out, "\n")
}

func ninjaTestKitchenEquipment(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("ul.products-list li.product").Each(func(_ int, item *goquery.Selection) {
		name := item.Find("div.name-container h3").First()
		if name.Length() == 0 {
			return
		}
		out = append(out, ninjaTestKitchenStrippedText(name))
	})
	return out
}

func ninjaTestKitchenKeywords(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	container := ctx.DOM.Selection("div.single-hero__title h6")
	if container == nil {
		return out
	}
	container.Find(`a[href*='/recipe_cat/']`).Each(func(_ int, link *goquery.Selection) {
		out = append(out, ninjaTestKitchenStrippedText(link))
	})
	return out
}

func ninjaTestKitchenAllDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// ninjaTestKitchenStrippedText mirrors BeautifulSoup's get_text(strip=True).
func ninjaTestKitchenStrippedText(selection *goquery.Selection) string {
	var b strings.Builder
	ninjaTestKitchenWalkText(selection, func(text string) {
		b.WriteString(strings.TrimSpace(text))
	})
	return b.String()
}

// ninjaTestKitchenRawText mirrors BeautifulSoup's get_text() without stripping.
func ninjaTestKitchenRawText(selection *goquery.Selection) string {
	var b strings.Builder
	ninjaTestKitchenWalkText(selection, func(text string) {
		b.WriteString(text)
	})
	return b.String()
}

func ninjaTestKitchenWalkText(selection *goquery.Selection, visit func(string)) {
	if selection == nil {
		return
	}
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		switch goquery.NodeName(child) {
		case "#text":
			visit(child.Text())
		case "#comment", "script", "style", "template":
			return
		default:
			ninjaTestKitchenWalkText(child, visit)
		}
	})
}
