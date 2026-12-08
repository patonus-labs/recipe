package sites

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Xiachufang ports recipe_scrapers.Xiachufang for xiachufang.com.
var xiachufangScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return xiachufangStrippedText(ctx, "div.author a"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "div.recipe-cats > a"), ", "), true, nil
		},
		"description": xiachufangDescription,
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "div.ings tr.delimiter td.name", "div.ings tr:not(.delimiter)")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return xiachufangIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(xiachufangInstructions(ctx), "\n"), true, nil
		},
		"ratings": func(ctx *Context) (any, bool, error) {
			return nil, true, errors.New("xiachufang: schema is not schema.org")
		},
		"ratings_count": func(ctx *Context) (any, bool, error) {
			return nil, true, errors.New("xiachufang: schema is not schema.org")
		},
		"keywords": xiachufangKeywords,
		"language": func(*Context) (any, bool, error) {
			return "zh-CN", true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "下厨房", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return xiachufangStrippedText(ctx, "h1.page-title"), true, nil
		},
		"total_time": func(*Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException(return_value=None).
			return nil, true, nil
		},
		"yields": func(*Context) (any, bool, error) {
			// Upstream raises FieldNotProvidedByWebsiteException(return_value=None).
			return nil, true, nil
		},
	},
}

func xiachufangSelection(ctx *Context, selector string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	return ctx.DOM.Selection(selector)
}

// xiachufangStrippedText mirrors BeautifulSoup's get_text(strip=True): every
// text node is stripped and concatenated without a separator.
func xiachufangStrippedText(ctx *Context, selector string) string {
	return xiachufangStrippedSelectionText(ctx, xiachufangSelection(ctx, selector))
}

func xiachufangIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	rows := ctx.DOM.Selections("div.ings table tr:not(.delimiter)")
	if rows == nil {
		return []string{}
	}
	out := make([]string, 0, rows.Length())
	rows.Each(func(_ int, row *goquery.Selection) {
		nameCell := row.Find("td.name").First()
		if nameCell.Length() == 0 {
			return
		}
		name := xiachufangStrippedSelectionText(ctx, nameCell)
		unit := ""
		if unitCell := row.Find("td.unit").First(); unitCell.Length() > 0 {
			unit = xiachufangStrippedSelectionText(ctx, unitCell)
		}
		out = append(out, strings.TrimSpace(unit+" "+name))
	})
	return out
}

func xiachufangStrippedSelectionText(ctx *Context, selection *goquery.Selection) string {
	if ctx == nil || ctx.DOM == nil || selection == nil {
		return ""
	}
	var b strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(value))
	}
	return b.String()
}

func xiachufangInstructions(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	steps := ctx.DOM.Selections("div.steps ol li p.text")
	if steps == nil {
		return []string{}
	}
	out := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		text := xiachufangStrippedSelectionText(ctx, step)
		if text != "" {
			out = append(out, text)
		}
	})
	return out
}

func xiachufangDescription(ctx *Context) (any, bool, error) {
	desc := xiachufangSelection(ctx, "div.desc")
	if desc == nil {
		return nil, true, normalize.ErrElementNotFound
	}
	text := xiachufangStrippedSelectionText(ctx, desc)
	if tip := xiachufangSelection(ctx, "div.tip"); tip != nil {
		text += "\n[小贴士]: " + normalize.String(tip.Text())
	}
	return text, true, nil
}

func xiachufangKeywords(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	script := ctx.DOM.Selection(`script[type="application/ld+json"]`)
	if script == nil {
		return nil, true, nil
	}
	var recipe map[string]any
	if err := json.Unmarshal([]byte(script.Text()), &recipe); err != nil {
		return nil, true, err
	}
	value, ok := recipe["keywords"]
	if !ok {
		return nil, true, fmt.Errorf("xiachufang: keywords missing from JSON-LD")
	}
	switch keywords := value.(type) {
	case []any:
		out := make([]string, 0, len(keywords))
		for _, keyword := range keywords {
			out = append(out, normalize.String(fmt.Sprint(keyword)))
		}
		return out, true, nil
	case string:
		// Python iterates a string character by character here.
		out := make([]string, 0, len(keywords))
		for _, char := range keywords {
			out = append(out, normalize.String(string(char)))
		}
		return out, true, nil
	default:
		return nil, true, fmt.Errorf("xiachufang: unsupported keywords type %T", value)
	}
}
