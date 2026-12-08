package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Hogarmania ports recipe_scrapers.Hogarmania for hogarmania.com.
var hogarmaniaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cook_time": hogarmaniaCookTime,
		"instructions": func(ctx *Context) (any, bool, error) {
			return hogarmaniaInstructions(ctx), true, nil
		},
		"prep_time": hogarmaniaPrepTime,
		"site_name": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, "meta[property='og:site_name']", "content"), true, nil
		},
		"total_time": hogarmaniaTotalTime,
	},
}

func hogarmaniaCookTime(ctx *Context) (any, bool, error) {
	minutes, _, err := hogarmaniaDuration(ctx, "cookTime")
	if err != nil {
		return nil, true, err
	}
	return minutes, true, nil
}

func hogarmaniaPrepTime(ctx *Context) (any, bool, error) {
	minutes, _, err := hogarmaniaDuration(ctx, "prepTime")
	if err != nil {
		return nil, true, err
	}
	return minutes, true, nil
}

func hogarmaniaTotalTime(ctx *Context) (any, bool, error) {
	total, ok, err := hogarmaniaDuration(ctx, "totalTime")
	if err != nil {
		return nil, true, err
	}
	if ok && total != 0 {
		return total, true, nil
	}
	prep, _, err := hogarmaniaDuration(ctx, "prepTime")
	if err != nil {
		return nil, true, err
	}
	cook, _, err := hogarmaniaDuration(ctx, "cookTime")
	if err != nil {
		return nil, true, err
	}
	if prep+cook != 0 {
		return prep + cook, true, nil
	}
	return 0, true, nil
}

// hogarmaniaDuration ports the site's _get_duration: it accepts a plain
// duration value or a Duration object carrying "@value" or "maxValue".
func hogarmaniaDuration(ctx *Context, field string) (int, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return 0, false, nil
	}
	raw := ctx.Schema.Raw()
	if raw == nil {
		return 0, false, nil
	}
	value, ok := raw[field]
	if !ok || value == nil {
		return 0, false, nil
	}
	if object, isObject := value.(map[string]any); isObject {
		if atValue := object["@value"]; hogarmaniaTruthy(atValue) {
			value = atValue
		} else {
			value = object["maxValue"]
		}
	}
	if !hogarmaniaTruthy(value) {
		return 0, false, nil
	}
	minutes, ok, err := normalize.Minutes(value)
	if err != nil || !ok {
		return 0, false, err
	}
	return minutes, true, nil
}

func hogarmaniaTruthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case bool:
		return v
	case int:
		return v != 0
	case float64:
		return v != 0
	case []any:
		return len(v) > 0
	case map[string]any:
		return len(v) > 0
	default:
		return true
	}
}

func hogarmaniaInstructions(ctx *Context) string {
	if ctx != nil && ctx.Schema != nil {
		if value := ctx.Schema.Instructions(); value != "" {
			return value
		}
	}
	return hogarmaniaFallbackInstructions(ctx)
}

// hogarmaniaFallbackInstructions handles older pages without recipeInstructions:
// collect every sibling of the first h2 mentioning "elaboraci" until the next h2.
func hogarmaniaFallbackInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	main := ctx.DOM.Selection("main")
	if main == nil {
		main = ctx.DOM.Selection("#content-body")
	}
	if main == nil {
		return ""
	}
	headings := main.Find("h2")
	if headings == nil {
		return ""
	}
	var steps []string
	headings.EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		if !strings.Contains(strings.ToLower(heading.Text()), "elaboraci") {
			return true
		}
		for sibling := heading.Next(); sibling.Length() > 0; sibling = sibling.Next() {
			if goquery.NodeName(sibling) == "h2" {
				break
			}
			if text := normalize.String(sibling.Text()); text != "" {
				steps = append(steps, text)
			}
		}
		return false
	})
	return strings.Join(steps, "\n")
}
