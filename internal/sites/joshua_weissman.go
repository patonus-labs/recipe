package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// JoshuaWeissman ports recipe_scrapers.JoshuaWeissman for joshuaweissman.com.
var joshuaWeissmanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cook_time": func(ctx *Context) (any, bool, error) {
			return joshuaWeissmanSpanMinutes(ctx, "cook time")
		},
		"description": func(ctx *Context) (any, bool, error) {
			return joshuaWeissmanDescription(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, `span[style="font-weight:700"]`, "ul>li")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return joshuaWeissmanIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return joshuaWeissmanInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return joshuaWeissmanSpanMinutes(ctx, "prep time")
		},
		"total_time": joshuaWeissmanTotalTime,
		"yields":     joshuaWeissmanYields,
	},
}

func joshuaWeissmanDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	description := ctx.DOM.Selection("#viewer-foo")
	if description == nil {
		return ""
	}
	return description.Text()
}

// joshuaWeissmanSpanText returns the first span whose lowercased text contains
// needle, matching upstream's next((tag for tag in spans ...), None).
func joshuaWeissmanSpanText(ctx *Context, needle string) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	value := ""
	found := false
	spans := ctx.DOM.Selections("span")
	if spans == nil {
		return "", false
	}
	spans.EachWithBreak(func(_ int, span *goquery.Selection) bool {
		text := span.Text()
		if strings.Contains(strings.ToLower(text), needle) {
			value = text
			found = true
			return false
		}
		return true
	})
	return value, found
}

func joshuaWeissmanSpanMinutes(ctx *Context, needle string) (any, bool, error) {
	text, found := joshuaWeissmanSpanText(ctx, needle)
	if !found {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(text)
	if err != nil {
		return nil, true, err
	}
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func joshuaWeissmanTotalTime(ctx *Context) (any, bool, error) {
	prep, prepOK, err := joshuaWeissmanMinutes(ctx, "prep time")
	if err != nil {
		return nil, true, err
	}
	cook, cookOK, err := joshuaWeissmanMinutes(ctx, "cook time")
	if err != nil {
		return nil, true, err
	}
	total := 0
	if prepOK {
		total += prep
	}
	if cookOK {
		total += cook
	}
	if total <= 0 {
		return nil, true, nil
	}
	return total, true, nil
}

func joshuaWeissmanMinutes(ctx *Context, needle string) (int, bool, error) {
	value, handled, err := joshuaWeissmanSpanMinutes(ctx, needle)
	if err != nil || !handled {
		return 0, false, err
	}
	minutes, ok := value.(int)
	if !ok {
		return 0, false, nil
	}
	return minutes, true, nil
}

func joshuaWeissmanYields(ctx *Context) (any, bool, error) {
	text, found := joshuaWeissmanSpanText(ctx, "serving size")
	if !found {
		return nil, true, nil
	}
	value, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func joshuaWeissmanIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("ul li").Each(func(_ int, item *goquery.Selection) {
		if text := item.Text(); text != "" {
			out = append(out, normalize.String(text))
		}
	})
	return out
}

func joshuaWeissmanInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	lines := []string{}
	ctx.DOM.Selections("ol li").Each(func(_ int, item *goquery.Selection) {
		if text := item.Text(); text != "" {
			lines = append(lines, normalize.String(text))
		}
	})
	return strings.Join(lines, "\n")
}
