package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
)

// AlisoneRoman ports recipe_scrapers.AlisoneRoman for alisoneroman.com.
var alisoneRomanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, false, nil
			}
			return ctx.DOM.Text("p.gh-article-excerpt"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return alisoneRomanIngredients(ctx), true, nil
		},
		"ingredient_groups": alisoneRomanIngredientGroups,
	},
}

func alisoneRomanIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	section := ctx.DOM.Selection("section.gh-content")
	if section == nil {
		return out
	}
	seen := map[string]bool{}
	items := section.Find("ul > li")
	if items != nil {
		items.Each(func(_ int, item *goquery.Selection) {
			ingredient := alisoneRomanCleanIngredient(item.Text())
			if seen[ingredient] {
				return
			}
			seen[ingredient] = true
			out = append(out, ingredient)
		})
	}
	return out
}

// alisoneRomanCleanIngredient mirrors the site's whitespace cleanup and space
// removal before punctuation.
func alisoneRomanCleanIngredient(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	for _, punct := range []string{",", ".", "!", "?", ":"} {
		text = strings.ReplaceAll(text, " "+punct, punct)
	}
	return strings.TrimSpace(text)
}

func alisoneRomanIngredientGroups(ctx *Context) (any, bool, error) {
	ingredients := alisoneRomanIngredients(ctx)
	fallback := []grouping.Group{{Ingredients: ingredients}}
	if ctx == nil || ctx.DOM == nil {
		return fallback, true, nil
	}
	section := ctx.DOM.Selection("section.gh-content")
	if section == nil {
		return fallback, true, nil
	}

	lookup := make(map[string]string, len(ingredients))
	for _, ingredient := range ingredients {
		lookup[strings.ToLower(ingredient)] = ingredient
	}
	used := map[string]bool{}

	children := make([]*goquery.Selection, 0)
	section.Children().Filter("p, ul").Each(func(_ int, child *goquery.Selection) {
		children = append(children, child)
	})

	groups := make([]grouping.Group, 0)
	for i := 0; i < len(children); i++ {
		tag := children[i]
		if goquery.NodeName(tag) != "p" {
			continue
		}
		purpose := strings.TrimSpace(alisoneRomanStrippedText(ctx, tag))
		if !strings.HasSuffix(purpose, ":") {
			continue
		}
		if i+1 >= len(children) || goquery.NodeName(children[i+1]) != "ul" {
			continue
		}

		groupIngredients := make([]string, 0)
		children[i+1].Children().Filter("li").Each(func(_ int, item *goquery.Selection) {
			key := strings.ToLower(alisoneRomanCleanIngredient(item.Text()))
			original, ok := lookup[key]
			if !ok || used[key] {
				return
			}
			groupIngredients = append(groupIngredients, original)
			used[key] = true
		})
		if len(groupIngredients) > 0 {
			groups = append(groups, grouping.Group{
				Ingredients: groupIngredients,
				Purpose:     purpose,
			})
		}
	}

	if len(groups) == 0 {
		return fallback, true, nil
	}
	return groups, true, nil
}

// alisoneRomanStrippedText mirrors BeautifulSoup's get_text(strip=True): every
// text node is stripped and concatenated without separators.
func alisoneRomanStrippedText(ctx *Context, selection *goquery.Selection) string {
	var b strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(node))
	}
	return b.String()
}
