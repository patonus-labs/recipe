package sites

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Tofoo ports recipe_scrapers.Tofoo for tofoo.co.uk.
var tofooScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "The Tofoo co.", true, nil
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			return tofooTime(ctx, "Cooking")
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".recipe_details__ingredient h5", ".recipe_details__ingredient li")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return tofooIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(tofooInstructions(ctx), "\n"), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return tofooKeywords(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return tofooTime(ctx, "Prep")
		},
		"title": func(ctx *Context) (any, bool, error) {
			return tofooTitle(ctx), true, nil
		},
		"total_time": tofooTotalTime,
		"yields":     tofooYields,
	},
}

var tofooServesRegex = regexp.MustCompile(`Serves:[\t\n\v\f\r \p{Zs}]*(\d+)`)

// tofooHeroStat mirrors _find_hero_stat: it returns the text of the first
// hero stats item containing "<label>:".
func tofooHeroStat(ctx *Context, label string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	stats := ctx.DOM.Selection("ul.hero__stats")
	if stats == nil {
		return ""
	}
	needle := label + ":"
	found := ""
	stats.Find("li").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		text := item.Text()
		if strings.Contains(text, needle) {
			found = text
			return false
		}
		return true
	})
	return found
}

func tofooYields(ctx *Context) (any, bool, error) {
	text := tofooHeroStat(ctx, "Serves")
	if text == "" {
		return nil, true, nil
	}
	match := tofooServesRegex.FindStringSubmatch(text)
	if match == nil {
		return nil, true, nil
	}
	value, err := strconv.Atoi(match[1])
	if err != nil {
		return nil, true, err
	}
	yield, err := normalize.Yields(strconv.Itoa(value))
	if err != nil {
		return nil, true, err
	}
	return yield, true, nil
}

func tofooMinutes(ctx *Context, label string) (int, error) {
	text := tofooHeroStat(ctx, label)
	if text == "" {
		return 0, nil
	}
	minutes, ok, err := normalize.Minutes(text)
	if err != nil {
		return 0, err
	}
	if !ok {
		return 0, nil
	}
	return minutes, nil
}

// tofooTime returns zero when the hero stat is absent, matching upstream's
// explicit `0` fallback.
func tofooTime(ctx *Context, label string) (any, bool, error) {
	minutes, err := tofooMinutes(ctx, label)
	if err != nil {
		return nil, true, err
	}
	return minutes, true, nil
}

func tofooTotalTime(ctx *Context) (any, bool, error) {
	prep, err := tofooMinutes(ctx, "Prep")
	if err != nil {
		return nil, true, err
	}
	cook, err := tofooMinutes(ctx, "Cooking")
	if err != nil {
		return nil, true, err
	}
	return prep + cook, true, nil
}

func tofooTitle(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	content := ctx.DOM.Selection("div.hero__content")
	if content == nil {
		return ""
	}
	title := content.Find("h1").First()
	if title.Length() == 0 {
		return ""
	}
	return title.Text()
}

func tofooIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	container := ctx.DOM.Selection(".recipe_details__ingredients")
	if container == nil {
		return []string{}
	}
	items := container.Find("li")
	if items == nil {
		return []string{}
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, item.Text())
	})
	return out
}

func tofooInstructions(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	container := ctx.DOM.Selection(".recipe_details__steps")
	if container == nil {
		return []string{}
	}
	listContainer := container.Find(".recipe_details__steps__ol").First()
	if listContainer.Length() == 0 {
		return []string{}
	}
	list := listContainer.Find("ol").First()
	if list.Length() == 0 {
		return []string{}
	}
	items := list.Find("li")
	if items == nil {
		return []string{}
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, item.Text())
	})
	return out
}

func tofooKeywords(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	container := ctx.DOM.Selection("ul.hero__cats")
	if container == nil {
		return []string{}
	}
	items := container.Find("li")
	if items == nil {
		return []string{}
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, item.Text())
	})
	return out
}
