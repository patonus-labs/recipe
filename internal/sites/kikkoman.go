package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Kikkoman ports recipe_scrapers.Kikkoman for kikkoman.eu.
var kikkomanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Attr("meta[name=author]", "content"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return kikkomanCategory(ctx), true, nil
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return kikkomanTime(ctx, "cooking")
		},
		"ingredient_groups": kikkomanIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return kikkomanIngredients(ctx), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return kikkomanNutrients(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return kikkomanTime(ctx, "preparation")
		},
	},
}

// kikkomanStrippedText mirrors get_text(strip=True).
func kikkomanStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var b strings.Builder
	for _, value := range kikkomanTextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}

// kikkomanTextNodes collects descendant text nodes in document order.
func kikkomanTextNodes(selection *goquery.Selection) []string {
	if selection == nil {
		return nil
	}
	var out []string
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				out = append(out, child.Text())
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return out
}

// kikkomanIngredients joins each amount and label with a single space,
// replacing the narrow no-break space used by the site.
func kikkomanIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	elements := ctx.DOM.Selections(".bb-ingredients-calculator__ingredient")
	if elements == nil {
		return out
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		amount := ""
		if tag := element.Find(".bb-ingredients-calculator__ingredient__amount").First(); tag.Length() > 0 {
			amount = kikkomanStrippedText(tag)
		}
		label := ""
		if tag := element.Find(".bb-ingredients-calculator__ingredient__label").First(); tag.Length() > 0 {
			label = kikkomanStrippedText(tag)
		}
		amount = strings.ReplaceAll(amount, "\u202f", " ")
		label = strings.ReplaceAll(label, "\u202f", " ")
		if amount == "" && label == "" {
			return
		}
		out = append(out, strings.TrimSpace(amount+" "+label))
	})
	return out
}

// kikkomanCategory splits the schema category on commas and trims each part.
func kikkomanCategory(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	raw, err := ctx.Schema.Category()
	if err != nil {
		return ""
	}
	parts := strings.Split(raw, ",")
	cleaned := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		cleaned = append(cleaned, part)
	}
	return strings.Join(cleaned, ", ")
}

// kikkomanNutrients trims the trailing "calories" unit and drops the nutrition
// map when the schema calories value is only the label.
func kikkomanNutrients(ctx *Context) map[string]string {
	out := map[string]string{}
	if ctx == nil || ctx.Schema == nil {
		return out
	}
	out = ctx.Schema.Nutrients()
	calories := out["calories"]
	if calories == "calories" {
		return map[string]string{}
	}
	if strings.HasSuffix(calories, "calories") {
		out["calories"] = strings.ReplaceAll(calories, " calories", "")
	}
	return out
}

// kikkomanIngredientGroups uses the site's flat ingredient extraction so the
// grouped values match those ingredients, as upstream does.
func kikkomanIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	ingredients := ctx.Ingredients
	if ingredients == nil {
		ingredients = kikkomanIngredients(ctx)
	}
	groups, err := grouping.WithSelectorsDocument(
		ingredients,
		ctx.DOM,
		".bb-ingredients-calculator__content .bb-ingredients-calculator__ingredient__subtitle",
		".bb-ingredients-calculator__content .bb-ingredients-calculator__ingredient",
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// kikkomanTime ports _get_time: find the detail containing "<label> time" and
// read the preceding sibling span. A missing item yields no value.
func kikkomanTime(ctx *Context, label string) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	items := ctx.DOM.Selections(".bb-recipe-detail__preparation-time__detailed-item--detail")
	if items == nil {
		return nil, true, nil
	}
	var item *goquery.Selection
	items.EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		if strings.Contains(candidate.Text(), label+" time") {
			item = candidate
			return false
		}
		return true
	})
	value := ""
	if item != nil {
		if span := item.PrevAllFiltered("span").First(); span.Length() > 0 {
			value = kikkomanStrippedText(span)
		}
	}
	minutes, ok, err := normalize.Minutes(value)
	if err != nil || !ok {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return minutes, true, nil
}
