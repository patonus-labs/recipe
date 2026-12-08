//nolint:nilerr // schema/parse errors map to unavailable values
package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var (
	meljoulwanTotalTimePattern = regexp.MustCompile(`Total time\s*:?\s*(\d+)\s*(?:minutes|min)`)
	meljoulwanPrepTimePattern  = regexp.MustCompile(`Prep\s*:?\s*(\d+)\s*(?:minutes|min)`)
	meljoulwanCookTimePattern  = regexp.MustCompile(`Cook\s*:?\s*(\d+)\s*(?:minutes|min)`)
	meljoulwanServesPattern    = regexp.MustCompile(`Serves\s(\d+)`)
	meljoulwanServesAltPattern = regexp.MustCompile(`Serves\s(\d+)\s*\|\s*Total time\s*:?\s*\d+\s*minutes\s*\|`)
)

// Meljoulwan ports recipe_scrapers.Meljoulwan for meljoulwan.com.
var meljoulwanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":   meljoulwanAuthor,
		"category": meljoulwanCategory,
		"cook_time": func(ctx *Context) (any, bool, error) {
			return meljoulwanMinutes(ctx, meljoulwanCookTimePattern)
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".tabbed-list h6", ".tabbed-list li")
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return meljoulwanIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return meljoulwanInstructions(ctx), true, nil
		},
		"language": func(ctx *Context) (any, bool, error) {
			return "en-US", true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			return meljoulwanMinutes(ctx, meljoulwanPrepTimePattern)
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "title"), true, nil
		},
		"total_time": meljoulwanTotalTime,
		"yields":     meljoulwanYields,
	},
}

func meljoulwanAuthor(ctx *Context) (any, bool, error) {
	return Text(ctx, ".post-author span"), true, nil
}

func meljoulwanCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	categories := []string{}
	ctx.DOM.Selections(".post-info .post-category a").Each(func(_ int, link *goquery.Selection) {
		text := link.Text()
		if text != "Blog" {
			categories = append(categories, text)
		}
	})
	return strings.Join(categories, ","), true, nil
}

// meljoulwanExtractInfo ports _extract_info: search the stripped .recipe-copy
// text and return the first capture group.
func meljoulwanExtractInfo(ctx *Context, pattern *regexp.Regexp) (string, bool) {
	if ctx == nil || ctx.DOM == nil {
		return "", false
	}
	selection := ctx.DOM.Selection(".recipe-copy")
	if selection == nil {
		return "", false
	}
	match := pattern.FindStringSubmatch(strings.TrimSpace(selection.Text()))
	if len(match) < 2 {
		return "", false
	}
	return match[1], true
}

// meljoulwanMinutes reads a prep/cook pattern. Missing or malformed values
// return nil instead of reproducing PYBUG-0026's AttributeError.
func meljoulwanMinutes(ctx *Context, pattern *regexp.Regexp) (any, bool, error) {
	raw, ok := meljoulwanExtractInfo(ctx, pattern)
	if !ok {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(raw)
	if err != nil || !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func meljoulwanTotalTime(ctx *Context) (any, bool, error) {
	if raw, ok := meljoulwanExtractInfo(ctx, meljoulwanTotalTimePattern); ok {
		if minutes, ok, err := normalize.Minutes(raw); err == nil && ok {
			return minutes, true, nil
		}
	}
	// The upstream helper raised when the total-time text was absent, so the
	// intended prep + cook fallback was unreachable. Return an empty value
	// instead of reproducing PYBUG-0026's AttributeError.
	return nil, true, nil
}

func meljoulwanYields(ctx *Context) (any, bool, error) {
	raw, ok := meljoulwanExtractInfo(ctx, meljoulwanServesPattern)
	if !ok {
		raw, ok = meljoulwanExtractInfo(ctx, meljoulwanServesAltPattern)
	}
	if !ok {
		return nil, true, nil
	}
	yields, err := normalize.Yields(raw)
	if err != nil {
		return nil, true, nil
	}
	return yields, true, nil
}

func meljoulwanIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	ingredients := []string{}
	ctx.DOM.Selections(".tabbed-list ul li").Each(func(_ int, item *goquery.Selection) {
		ingredients = append(ingredients, strings.TrimSpace(item.Text()))
	})
	return ingredients
}

func meljoulwanInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := []string{}
	ctx.DOM.Selections(".numbered-list .num-list-group").Each(func(_ int, group *goquery.Selection) {
		copySelection := group.Find(".num-list-copy").First()
		if copySelection.Length() == 0 {
			return
		}
		steps = append(steps, strings.TrimSpace(copySelection.Text()))
	})
	return strings.Join(steps, "\n")
}
