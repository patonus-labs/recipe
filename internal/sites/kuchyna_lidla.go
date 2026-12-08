package sites

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// KuchynaLidla ports recipe_scrapers.KuchynaLidla for kuchynalidla.sk.
var kuchynaLidlaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": func(ctx *Context) (any, bool, error) {
			return kuchynaLidlaCategory(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return kuchynaLidlaIngredientGroups(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return kuchynaLidlaIngredients(ctx), true, nil
		},
		"instructions_list": func(ctx *Context) (any, bool, error) {
			return kuchynaLidlaInstructionsList(ctx), true, nil
		},
		"language": func(ctx *Context) (any, bool, error) {
			return kuchynaLidlaLanguage(ctx), true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return kuchynaLidlaYields(ctx), true, nil
		},
	},
}

var kuchynaLidlaNewlines = regexp.MustCompile(`[\n\r]{3,10}`)

var kuchynaLidlaLineBreaks = regexp.MustCompile(`\r\n|[\n\r\v\f\x{1c}\x{1d}\x{1e}\x{85}\x{2028}\x{2029}]`)

// kuchynaLidlaSplitLines ports Python's str.splitlines, including its handling
// of a trailing line break.
func kuchynaLidlaSplitLines(value string) []string {
	if value == "" {
		return nil
	}
	matches := kuchynaLidlaLineBreaks.FindAllStringIndex(value, -1)
	if len(matches) == 0 {
		return []string{value}
	}
	lines := make([]string, 0, len(matches)+1)
	start := 0
	for _, match := range matches {
		lines = append(lines, value[start:match[0]])
		start = match[1]
	}
	if start < len(value) {
		lines = append(lines, value[start:])
	}
	return lines
}

func kuchynaLidlaStringList(value any) []string {
	switch typed := value.(type) {
	case string:
		if typed == "" {
			return nil
		}
		return []string{typed}
	case []string:
		if len(typed) == 0 {
			return nil
		}
		return typed
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if item == nil {
				continue
			}
			out = append(out, fmt.Sprint(item))
		}
		return out
	default:
		if value == nil {
			return nil
		}
		return []string{fmt.Sprint(value)}
	}
}

func kuchynaLidlaRawGroups(ctx *Context) []string {
	if ctx == nil || ctx.Schema == nil {
		return nil
	}
	raw := ctx.Schema.Raw()["recipeIngredient"]
	parts := kuchynaLidlaStringList(raw)
	if len(parts) == 0 {
		parts = kuchynaLidlaStringList(ctx.Schema.Raw()["raw_groups"])
	}
	if len(parts) == 0 {
		return nil
	}
	joined := strings.ReplaceAll(strings.Join(parts, ""), "<br>", "")
	groups := kuchynaLidlaNewlines.Split(joined, -1)
	out := make([]string, 0, len(groups))
	for _, group := range groups {
		if normalize.String(group) != "" {
			out = append(out, group)
		}
	}
	return out
}

func kuchynaLidlaIngredientGroups(ctx *Context) []grouping.Group {
	rawGroups := kuchynaLidlaRawGroups(ctx)
	if len(rawGroups) == 0 {
		return nil
	}
	if len(rawGroups) == 1 {
		return []grouping.Group{{
			Ingredients: kuchynaLidlaSplitLines(rawGroups[0]),
		}}
	}
	if len(rawGroups)%2 == 1 {
		rawGroups = rawGroups[1:]
	}
	groups := make([]grouping.Group, 0, len(rawGroups)/2)
	for i := 0; i+1 < len(rawGroups); i += 2 {
		purpose := rawGroups[i]
		ingredients := make([]string, 0)
		for _, line := range kuchynaLidlaSplitLines(rawGroups[i+1]) {
			if normalized := normalize.String(line); normalized != "" {
				ingredients = append(ingredients, normalized)
			}
		}
		groups = append(groups, grouping.Group{
			Ingredients: ingredients,
			Purpose:     purpose,
		})
	}
	return groups
}

func kuchynaLidlaIngredients(ctx *Context) []string {
	groups := kuchynaLidlaIngredientGroups(ctx)
	ingredients := make([]string, 0)
	for _, group := range groups {
		ingredients = append(ingredients, group.Ingredients...)
	}
	return ingredients
}

func kuchynaLidlaCategory(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	category, err := ctx.Schema.Category()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(category)
}

func kuchynaLidlaYields(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	yields, err := ctx.Schema.Yields()
	if err != nil {
		return ""
	}
	yields = strings.ReplaceAll(yields, "servings", "porcií")
	yields = strings.ReplaceAll(yields, "serving", "porcia")
	return yields
}

func kuchynaLidlaInstructionsList(ctx *Context) []string {
	if ctx == nil || ctx.Schema == nil {
		return nil
	}
	parts := kuchynaLidlaNewlines.Split(ctx.Schema.Instructions(), -1)
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if normalized := normalize.String(part); normalized != "" {
			out = append(out, normalized)
		}
	}
	return out
}

func kuchynaLidlaLanguage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	candidates := make([]string, 0, 2)
	seen := map[string]bool{}
	add := func(language string) {
		if seen[language] {
			return
		}
		seen[language] = true
		candidates = append(candidates, language)
	}
	if html := ctx.DOM.Selection("html[lang]"); html != nil {
		add(ctx.DOM.Attr("html[lang]", "lang"))
	}
	meta := ctx.DOM.Selections("meta[http-equiv][content]")
	if meta != nil {
		meta.EachWithBreak(func(_ int, item *goquery.Selection) bool {
			httpEquiv, _ := item.Attr("http-equiv")
			if !strings.EqualFold(httpEquiv, "content-language") {
				return true
			}
			content, _ := item.Attr("content")
			language := strings.SplitN(content, ",", 2)[0]
			if language != "" {
				add(language)
			}
			return false
		})
	}
	if len(candidates) > 1 {
		for i, candidate := range candidates {
			if candidate == "en" {
				candidates = append(candidates[:i], candidates[i+1:]...)
				break
			}
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	return candidates[0]
}
