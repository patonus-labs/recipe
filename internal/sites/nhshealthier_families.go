package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/normalize"
)

var (
	nhsPrepRegex   = regexp.MustCompile(`Prep: (\d+) mins`)
	nhsCookRegex   = regexp.MustCompile(`Cook: (\d+) mins`)
	nhsServesRegex = regexp.MustCompile(`Serves (\d+)`)
)

// nHSHealthierFamiliesScraper ports recipe_scrapers.NHSHealthierFamilies for
// nhs.uk.
var nHSHealthierFamiliesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "NHS Better Health", true, nil
		},
		"cook_time": func(ctx *Context) (any, bool, error) {
			minutes := nHSHealthierFamiliesTime(ctx, nhsCookRegex)
			return minutes, true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".nhsuk-grid-column-one-third h3", ".nhsuk-grid-column-one-third li")
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return nHSHealthierFamiliesInstructions(ctx), true, nil
		},
		"prep_time": func(ctx *Context) (any, bool, error) {
			minutes := nHSHealthierFamiliesTime(ctx, nhsPrepRegex)
			return minutes, true, nil
		},
		"title": nHSHealthierFamiliesTitle,
		"total_time": func(ctx *Context) (any, bool, error) {
			prep := nHSHealthierFamiliesTime(ctx, nhsPrepRegex)
			cook := nHSHealthierFamiliesTime(ctx, nhsCookRegex)
			return prep + cook, true, nil
		},
		"yields": nHSHealthierFamiliesYields,
	},
}

// nHSHealthierFamiliesContent concatenates the recipe description paragraphs
// without separators, matching upstream's "".join of get_text().
func nHSHealthierFamiliesContent(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.bh-recipe__description")
	if container == nil {
		return ""
	}
	var content strings.Builder
	container.Find("p").Each(func(_ int, paragraph *goquery.Selection) {
		content.WriteString(paragraph.Text())
	})
	return content.String()
}

func nHSHealthierFamiliesTime(ctx *Context, pattern *regexp.Regexp) int {
	content := nHSHealthierFamiliesContent(ctx)
	match := pattern.FindString(content)
	if match == "" {
		return 0
	}
	minutes, ok, err := normalize.Minutes(match)
	if err != nil || !ok {
		return 0
	}
	return minutes
}

func nHSHealthierFamiliesTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	title := normalize.String(ctx.DOM.Text("h1"))
	title = strings.TrimSuffix(title, " recipe")
	return title, true, nil
}

func nHSHealthierFamiliesYields(ctx *Context) (any, bool, error) {
	content := nHSHealthierFamiliesContent(ctx)
	match := nhsServesRegex.FindString(content)
	if match == "" {
		return nil, true, nil
	}
	yields, err := normalize.Yields(match)
	if err != nil {
		return nil, true, nil //nolint:nilerr // upstream raises when no yield is parseable
	}
	return yields, true, nil
}

func nHSHealthierFamiliesInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.bh-recipe-instructions")
	if container == nil {
		return ""
	}
	list := container.Find("ol").First()
	if list.Length() == 0 {
		return ""
	}
	steps := []string{}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		paragraph := item.Find("p").First()
		if paragraph.Length() == 0 {
			return
		}
		steps = append(steps, normalize.String(paragraph.Text()))
	})
	return strings.Join(steps, "\n")
}
