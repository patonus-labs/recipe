package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var (
	streetKitchenTimeMetadata = regexp.MustCompile(`(?i)^(Elkészítési|Sütési|Hűtési|Pácolási|Pihentetési)\s+idő\s*:`)
	streetKitchenPrepTime     = regexp.MustCompile(`(?i)^Elkészítési\s+idő\s*:\s*(.+)$`)
)

// StreetKitchen ports recipe_scrapers.StreetKitchen for streetkitchen.hu.
var streetKitchenScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return streetKitchenIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return streetKitchenIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return streetKitchenInstructions(ctx), true, nil
		},
		"total_time": streetKitchenTotalTime,
	},
}

func streetKitchenIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("div.w-full.rounded-b-md div.my-2.flex.items-center.gap-2.text-lg").Each(func(_ int, item *goquery.Selection) {
		text := streetKitchenIngredientText(ctx, item)
		if text != "" {
			out = append(out, text)
		}
	})
	return out
}

// streetKitchenIngredientText joins the direct child div texts with spaces and
// removes the spacing introduced around parentheses.
func streetKitchenIngredientText(ctx *Context, item *goquery.Selection) string {
	parts := []string{}
	item.ChildrenFiltered("div").Each(func(_ int, child *goquery.Selection) {
		text := streetKitchenText(ctx, child, " ")
		if text != "" {
			parts = append(parts, text)
		}
	})
	if len(parts) == 0 {
		return ""
	}
	text := strings.Join(parts, " ")
	text = strings.ReplaceAll(text, "( ", "(")
	text = strings.ReplaceAll(text, " )", ")")
	return text
}

func streetKitchenIngredientGroups(ctx *Context) []grouping.Group {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups
	}
	ctx.DOM.Selections("div.w-full.rounded-b-md > div > div").Each(func(_ int, block *goquery.Selection) {
		purpose := ""
		heading := block.Find("h5.text-lg.font-bold").First()
		if heading.Length() > 0 {
			purpose = streetKitchenText(ctx, heading, "")
		}

		ingredients := []string{}
		block.Find("div.my-2.flex.items-center.gap-2.text-lg").Each(func(_ int, item *goquery.Selection) {
			text := streetKitchenIngredientText(ctx, item)
			if text != "" {
				ingredients = append(ingredients, text)
			}
		})
		if len(ingredients) > 0 {
			groups = append(groups, grouping.Group{Ingredients: ingredients, Purpose: purpose})
		}
	})
	if len(groups) > 0 {
		return groups
	}

	ingredients := ctx.Ingredients
	if ingredients == nil {
		ingredients = streetKitchenIngredients(ctx)
	}
	return []grouping.Group{{Ingredients: append([]string(nil), ingredients...)}}
}

func streetKitchenInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("article.recipe-article")
	if container == nil {
		container = ctx.DOM.Selection("div.recipe-article")
	}
	if container == nil {
		return ""
	}

	lines := []string{}
	container.Children().EachWithBreak(func(_ int, child *goquery.Selection) bool {
		switch goquery.NodeName(child) {
		case "p", "span":
			if text := streetKitchenText(ctx, child, " "); text != "" {
				lines = append(lines, text)
			}
		case "ol":
			child.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
				if text := streetKitchenText(ctx, item, " "); text != "" {
					lines = append(lines, text)
				}
			})
		case "ul":
			if len(lines) == 0 && streetKitchenIsTimesMetadata(ctx, child) {
				return true
			}
			return false
		case "h2", "h3", "figure":
			return true
		default:
			return false
		}
		return true
	})
	return strings.Join(lines, "\n")
}

func streetKitchenIsTimesMetadata(ctx *Context, list *goquery.Selection) bool {
	items := list.ChildrenFiltered("li")
	if items.Length() == 0 {
		return false
	}
	valid := true
	items.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		text := streetKitchenText(ctx, item, " ")
		if text == "" || !streetKitchenTimeMetadata.MatchString(text) {
			valid = false
			return false
		}
		return true
	})
	return valid
}

func streetKitchenTotalTime(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		raw := ctx.Schema.Raw()
		for _, key := range []string{"totalTime", "prepTime", "cookTime"} {
			if _, ok := raw[key]; !ok {
				continue
			}
			if minutes, err := ctx.Schema.TotalTime(); err == nil {
				return minutes, true, nil
			}
			break
		}
	}

	if ctx != nil && ctx.DOM != nil {
		var total any
		found := false
		ctx.DOM.Selections("p").EachWithBreak(func(_ int, paragraph *goquery.Selection) bool {
			text := streetKitchenText(ctx, paragraph, " ")
			match := streetKitchenPrepTime.FindStringSubmatch(text)
			if match == nil {
				return true
			}
			minutes, ok, err := normalize.Minutes(strings.TrimSpace(match[1]))
			if err != nil || !ok {
				return true
			}
			total = minutes
			found = true
			return false
		})
		if found {
			return total, true, nil
		}
	}
	return nil, true, nil
}

// streetKitchenText mirrors BeautifulSoup get_text(separator, strip=True).
func streetKitchenText(ctx *Context, selection *goquery.Selection, separator string) string {
	if ctx == nil || ctx.DOM == nil || selection == nil {
		return ""
	}
	parts := []string{}
	for _, node := range ctx.DOM.TextNodes(selection) {
		if text := strings.TrimSpace(node); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, separator)
}
