package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// LoveFood ports recipe_scrapers.LoveFood for lovefood.com.
var loveFoodScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return loveFoodMeta(ctx, "og:article:author"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return loveFoodDetail(ctx, "Recipe Type:"), true, nil
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return loveFoodTime(ctx, "Cooking Time")
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			return loveFoodDetail(ctx, "Cuisine:"), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return loveFoodMeta(ctx, "og:description"), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return loveFoodMeta(ctx, "og:image"), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".layout__item strong", `.layout__item ul[name="ingredients-metric"] li`)
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return loveFoodIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return loveFoodInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return loveFoodTime(ctx, "Preparation Time")
		},
		"title": func(ctx *Context) (any, bool, error) {
			return loveFoodMeta(ctx, "og:title"), true, nil
		},
		"total_time": loveFoodTotalTime,
		"yields":     loveFoodYields,
	},
}

// loveFoodMeta returns a meta content value chosen by name. The upstream
// method indexes straight into the element, so a missing element yields no
// value rather than an empty string.
func loveFoodMeta(ctx *Context, name string) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	meta := ctx.DOM.Selection("meta[name='" + name + "']")
	if meta == nil {
		return nil
	}
	if value, ok := meta.Attr("content"); ok {
		return value
	}
	return nil
}

// loveFoodListItem finds the first li whose text contains label, mirroring
// soupsieve's li:-soup-contains('label').
func loveFoodListItem(ctx *Context, label string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	var match *goquery.Selection
	items := ctx.DOM.Selections("li")
	if items == nil {
		return nil
	}
	items.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if strings.Contains(item.Text(), label) {
			match = item
			return false
		}
		return true
	})
	return match
}

// loveFoodLabeledText returns the part of the matched li after the first
// colon, mirroring get_text(strip=True).split(":", 1)[-1].strip().
func loveFoodLabeledText(ctx *Context, label string) (string, bool) {
	item := loveFoodListItem(ctx, label)
	if item == nil {
		return "", false
	}
	parts := strings.SplitN(loveFoodStrippedText(ctx, item), ":", 2)
	return strings.TrimSpace(parts[len(parts)-1]), true
}

func loveFoodDetail(ctx *Context, label string) any {
	value, ok := loveFoodLabeledText(ctx, label)
	if !ok {
		return nil
	}
	return value
}

func loveFoodTime(ctx *Context, label string) (any, bool, error) {
	text, ok := loveFoodLabeledText(ctx, label)
	if !ok {
		return nil, true, nil
	}
	minutes, parsed, err := normalize.Minutes(text)
	if err != nil {
		return nil, true, err
	}
	if !parsed {
		return nil, true, nil
	}
	return minutes, true, nil
}

func loveFoodTotalTime(ctx *Context) (any, bool, error) {
	prepValue, _, err := loveFoodTime(ctx, "Preparation Time")
	if err != nil {
		return nil, true, err
	}
	cookValue, _, err := loveFoodTime(ctx, "Cooking Time")
	if err != nil {
		return nil, true, err
	}
	prep, _ := prepValue.(int)
	cook, _ := cookValue.(int)
	total := prep + cook
	if total <= 0 {
		return nil, true, nil
	}
	return total, true, nil
}

func loveFoodYields(ctx *Context) (any, bool, error) {
	text, ok := loveFoodLabeledText(ctx, "Serves:")
	if !ok {
		return nil, true, nil
	}
	yields, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

func loveFoodIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	items := ctx.DOM.Selections(`ul[name="ingredients-metric"] li`)
	if items == nil {
		return []string{}
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, loveFoodStrippedText(ctx, item))
	})
	return out
}

func loveFoodInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	items := ctx.DOM.Selections("div.content__step-by-step ol li")
	if items == nil {
		return ""
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, loveFoodStrippedText(ctx, item))
	})
	return strings.Join(out, "\n")
}

// loveFoodStrippedText mirrors BeautifulSoup's get_text(strip=True): every
// text node is stripped and concatenated without a separator.
func loveFoodStrippedText(ctx *Context, selection *goquery.Selection) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	var builder strings.Builder
	for _, value := range ctx.DOM.TextNodes(selection) {
		builder.WriteString(strings.TrimSpace(value))
	}
	return builder.String()
}
