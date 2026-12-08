package sites

import (
	"encoding/json"
	"html"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// EatWell101 ports recipe_scrapers.EatWell101 for eatwell101.com.
var eatWell101Scraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": func(ctx *Context) (any, bool, error) {
			if ctx == nil {
				return nil, true, nil
			}
			if ctx.Schema != nil {
				if category, err := ctx.Schema.Category(); err == nil {
					return html.UnescapeString(category), true, nil
				}
			}
			if category, ok := eatWell101ScriptCategory(ctx); ok {
				return html.UnescapeString(normalize.String(category)), true, nil
			}
			return nil, true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return eatWell101Description(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return eatWell101Ingredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return eatWell101Instructions(ctx), true, nil
		},
	},
}

func eatWell101Description(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.saveurteaser")
	if container == nil {
		return ""
	}
	return container.Text()
}

func eatWell101Ingredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	heading := eatWell101FindHeading(ctx, func(text string) bool {
		return strings.Contains(strings.ToLower(text), "ingredients")
	})
	if heading == nil {
		return out
	}
	list := heading.NextAllFiltered("ul").First()
	if list.Length() == 0 {
		list = heading.NextAll().Find("ul").First()
	}
	if list.Length() == 0 {
		return out
	}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func eatWell101Instructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	heading := eatWell101FindHeading(ctx, func(text string) bool {
		return text == "Directions"
	})
	if heading == nil {
		return ""
	}
	out := []string{}
	for sibling := heading.Next(); sibling.Length() > 0; sibling = sibling.Next() {
		if goquery.NodeName(sibling) != "p" {
			break
		}
		if sibling.Find("strong").Length() == 0 {
			break
		}
		out = append(out, normalize.String(sibling.Text()))
	}
	return strings.Join(out, "\n")
}

// eatWell101FindHeading returns the first h2 whose BeautifulSoup string matches
// the supplied predicate.
func eatWell101FindHeading(ctx *Context, match func(string) bool) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	headings := ctx.DOM.Selections("h2")
	if headings == nil {
		return nil
	}
	var found *goquery.Selection
	headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		if match(heading.Text()) {
			found = heading
			return false
		}
		return true
	})
	return found
}

// eatWell101ScriptCategory reads recipeCategory from a CDATA-wrapped JSON-LD
// script. The shared schema parser currently drops these scripts; upstream's
// BeautifulSoup-based parser reads them, so the category field needs this
// focused fallback.
func eatWell101ScriptCategory(ctx *Context) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	scripts := ctx.DOM.Selections(`script[type="application/ld+json"]`)
	if scripts == nil {
		return "", false
	}
	category := ""
	found := false
	scripts.EachWithBreak(func(_ int, script *goquery.Selection) bool {
		raw := strings.TrimSpace(script.Text())
		raw = strings.TrimSpace(strings.TrimPrefix(raw, "// <![CDATA["))
		raw = strings.TrimSpace(strings.TrimSuffix(raw, "// ]]>"))
		var value any
		if err := json.Unmarshal([]byte(raw), &value); err != nil {
			return true
		}
		category, found = eatWell101FindRecipeCategory(value)
		return !found
	})
	return category, found
}

func eatWell101FindRecipeCategory(value any) (string, bool) {
	switch current := value.(type) {
	case map[string]any:
		if raw, ok := current["recipeCategory"]; ok {
			if category, ok := eatWell101CategoryString(raw); ok {
				return category, true
			}
		}
		for _, child := range current {
			if category, ok := eatWell101FindRecipeCategory(child); ok {
				return category, true
			}
		}
	case []any:
		for _, child := range current {
			if category, ok := eatWell101FindRecipeCategory(child); ok {
				return category, true
			}
		}
	}
	return "", false
}

func eatWell101CategoryString(value any) (string, bool) {
	switch current := value.(type) {
	case string:
		if current == "" {
			return "", false
		}
		return current, true
	case []any:
		parts := make([]string, 0, len(current))
		for _, item := range current {
			if text, ok := item.(string); ok && text != "" {
				parts = append(parts, normalize.String(text))
			}
		}
		if len(parts) == 0 {
			return "", false
		}
		return strings.Join(parts, ","), true
	default:
		return "", false
	}
}
