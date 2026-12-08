package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// CorrieCooks ports recipe_scrapers.CorrieCooks for corriecooks.com.
// Implemented fields: host, ingredient_groups, ingredients
var corrieCooksScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredients": func(ctx *Context) (any, bool, error) {
			return corrieCooksIngredients(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return corrieCooksIngredientGroups(ctx), true, nil
		},
	},
}

const corrieCooksIngredientParts = ".wprm-recipe-ingredient-amount, .wprm-recipe-ingredient-unit, .wprm-recipe-ingredient-name, .wprm-recipe-ingredient-notes"

func corrieCooksIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		text, heading, ok := corrieCooksParseIngredient(ctx, element)
		if ok && text != "" && !heading {
			out = append(out, text)
		}
	})
	return out
}

func corrieCooksIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	elements := ctx.DOM.Selections(".wprm-recipe-ingredient")
	if elements == nil {
		return groups
	}
	current := -1
	elements.Each(func(_ int, element *goquery.Selection) {
		text, heading, ok := corrieCooksParseIngredient(ctx, element)
		if !ok || text == "" {
			return
		}
		if heading {
			groups = append(groups, grouping.Group{
				Ingredients: []string{},
				Purpose:     text,
			})
			current = len(groups) - 1
			return
		}
		if current < 0 {
			groups = append(groups, grouping.Group{Ingredients: []string{}})
			current = len(groups) - 1
		}
		groups[current].Ingredients = append(groups[current].Ingredients, text)
	})
	return groups
}

func corrieCooksParseIngredient(ctx *Context, ingredient *goquery.Selection) (string, bool, bool) {
	name := ingredient.Find(".wprm-recipe-ingredient-name").First()
	if name.Length() == 0 {
		return "", false, false
	}
	heading := ingredient.Find(".wprm-recipe-ingredient-amount").Length() == 0 &&
		ingredient.Find(".wprm-recipe-ingredient-unit").Length() == 0 &&
		strings.HasSuffix(corrieCooksStrippedText(ctx, name), ":")

	parts := ingredient.Find(corrieCooksIngredientParts)
	texts := make([]string, 0, parts.Length())
	parts.Each(func(_ int, part *goquery.Selection) {
		texts = append(texts, corrieCooksSeparatedText(ctx, part))
	})
	return strings.TrimSpace(strings.Join(texts, " ")), heading, true
}

// corrieCooksSeparatedText mirrors BeautifulSoup's get_text(" ", strip=True)
// for one element.
func corrieCooksSeparatedText(ctx *Context, element *goquery.Selection) string {
	parts := []string{}
	for _, node := range ctx.DOM.TextNodes(element) {
		if node = strings.TrimSpace(node); node != "" {
			parts = append(parts, node)
		}
	}
	return strings.Join(parts, " ")
}

// corrieCooksStrippedText mirrors BeautifulSoup's get_text(strip=True) without
// a separator.
func corrieCooksStrippedText(ctx *Context, element *goquery.Selection) string {
	var builder strings.Builder
	for _, node := range ctx.DOM.TextNodes(element) {
		builder.WriteString(strings.TrimSpace(node))
	}
	return builder.String()
}
