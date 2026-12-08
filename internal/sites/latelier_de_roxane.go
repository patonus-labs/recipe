package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// LAtelierDeRoxane ports recipe_scrapers.LAtelierDeRoxane for
// latelierderoxane.com.
var lAtelierDeRoxaneScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cook_time": func(ctx *Context) (any, bool, error) {
			return lAtelierDeRoxaneMinutes(ctx, 2)
		},
		"description": func(ctx *Context) (any, bool, error) {
			return lAtelierDeRoxaneDescription(ctx), true, nil
		},
		"ingredient_groups": lAtelierDeRoxaneIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return lAtelierDeRoxaneIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return lAtelierDeRoxaneInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return lAtelierDeRoxaneMinutes(ctx, 1)
		},
		"title": func(ctx *Context) (any, bool, error) {
			return lAtelierDeRoxaneTitle(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return lAtelierDeRoxaneMinutes(ctx, 0)
		},
		"yields": lAtelierDeRoxaneYields,
	},
}

func lAtelierDeRoxaneTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	bloc := ctx.DOM.Selection("div.bloc_titreh1.bloc_blog")
	if bloc == nil {
		return ""
	}
	heading := bloc.Find("h1").First()
	if heading.Length() == 0 {
		return ""
	}
	return lAtelierDeRoxaneStrippedText(ctx, heading)
}

func lAtelierDeRoxaneDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	bloc := ctx.DOM.Selection("div.bloc_chapeau.bloc_blog")
	if bloc == nil {
		return ""
	}
	paragraph := bloc.Find("p").First()
	if paragraph.Length() == 0 {
		return ""
	}
	// Upstream calls get_text(strip=True) before normalize_string, so nested
	// tag boundaries do not introduce spaces.
	return normalize.String(lAtelierDeRoxaneStrippedText(ctx, paragraph))
}

func lAtelierDeRoxaneMinutes(ctx *Context, index int) (any, bool, error) {
	text, ok := lAtelierDeRoxaneTempsValue(ctx, index)
	if !ok {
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

func lAtelierDeRoxaneYields(ctx *Context) (any, bool, error) {
	text, ok := lAtelierDeRoxaneTempsValue(ctx, 4)
	if !ok {
		return nil, true, nil
	}
	value, err := normalize.Yields(text)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

// lAtelierDeRoxaneTempsValue ports _get_bloc_temps_value_by_index, including
// the stripped text concatenation of the indexed span.
func lAtelierDeRoxaneTempsValue(ctx *Context, index int) (string, bool) {
	if ctx == nil || ctx.DOM == nil || index < 0 {
		return "", false
	}
	bloc := ctx.DOM.Selection("div.bloc_temps.bloc_blog")
	if bloc == nil {
		return "", false
	}
	infos := bloc.Find("div.infos").First()
	if infos.Length() == 0 {
		return "", false
	}
	values := infos.Find("span.valeur")
	if values.Length() <= index {
		return "", false
	}
	return lAtelierDeRoxaneStrippedText(ctx, values.Eq(index)), true
}

func lAtelierDeRoxaneIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	ctx.DOM.Selections("div.ingredient").Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(lAtelierDeRoxaneStrippedText(ctx, item))
		if text != "" && !strings.Contains(text, ":") {
			out = append(out, text)
		}
	})
	return out
}

func lAtelierDeRoxaneIngredientGroups(ctx *Context) (any, bool, error) {
	groups := []grouping.Group{}
	if ctx == nil || ctx.DOM == nil {
		return groups, true, nil
	}
	current := grouping.Group{}
	appendCurrent := func() {
		if len(current.Ingredients) > 0 {
			groups = append(groups, current)
		}
	}
	ctx.DOM.Selections("div.ingredient").Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(lAtelierDeRoxaneStrippedText(ctx, item))
		if text == "" {
			return
		}
		if strings.Contains(text, ":") {
			appendCurrent()
			// Python's str.strip(":") leaves the space before the colon in
			// place, so purposes such as "Pour le gâteau " keep it.
			current = grouping.Group{Purpose: strings.Trim(text, ":")}
			return
		}
		current.Ingredients = append(current.Ingredients, text)
	})
	appendCurrent()
	return groups, true, nil
}

func lAtelierDeRoxaneInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	bloc := ctx.DOM.Selection("div.bloc_texte_simple.bloc_blog")
	if bloc == nil {
		return ""
	}
	lines := []string{}
	bloc.Find("li").Each(func(_ int, item *goquery.Selection) {
		lines = append(lines, normalize.String(lAtelierDeRoxaneStrippedText(ctx, item)))
	})
	return strings.Join(lines, "\n")
}

// lAtelierDeRoxaneStrippedText mirrors BeautifulSoup's get_text(strip=True):
// every text node is trimmed and concatenated without a separator.
func lAtelierDeRoxaneStrippedText(ctx *Context, selection *goquery.Selection) string {
	if ctx == nil || ctx.DOM == nil || selection == nil {
		return ""
	}
	var b strings.Builder
	for _, node := range ctx.DOM.TextNodes(selection) {
		b.WriteString(strings.TrimSpace(node))
	}
	return b.String()
}
