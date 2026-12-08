package sites

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Valdemarsro ports recipe_scrapers.Valdemarsro for valdemarsro.dk.
var valdemarsroScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":     valdemarsroCategory,
		"cook_time":    func(ctx *Context) (any, bool, error) { return valdemarsroTime(ctx, "Arbejdstid") },
		"total_time":   func(ctx *Context) (any, bool, error) { return valdemarsroTime(ctx, "Tid i alt") },
		"instructions": valdemarsroInstructions,
		"description":  valdemarsroDescription,
	},
}

var valdemarsroTimePattern = regexp.MustCompile(`((\d+) timer?\s*)?((\d+)\s*min.)?`)

func valdemarsroCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	bar := ctx.DOM.Selection("div.recipe-bar")
	if bar == nil {
		return "", true, nil
	}
	categories := []string{}
	bar.Find("[href]").Each(func(_ int, item *goquery.Selection) {
		href, _ := item.Attr("href")
		if strings.Contains(href, "/tag/") {
			return
		}
		categories = append(categories, item.Text())
	})
	return strings.Join(categories, ","), true, nil
}

func valdemarsroTime(ctx *Context, label string) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	labels := ctx.DOM.Selections("span.recipe-stat-label")
	if labels == nil {
		return nil, true, nil
	}
	var matched *goquery.Selection
	labels.EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if strings.Contains(item.Text(), label) {
			matched = item
			return false
		}
		return true
	})
	if matched == nil || matched.Parent().Length() == 0 {
		return nil, true, nil
	}
	strong := matched.Parent().Find("strong").First()
	if strong.Length() == 0 {
		return nil, true, nil
	}
	minutes := valdemarsroParseMinutes(strong.Text())
	if minutes <= 0 {
		return nil, true, nil
	}
	return minutes, true, nil
}

func valdemarsroParseMinutes(text string) int {
	match := valdemarsroTimePattern.FindStringSubmatch(text)
	if match == nil {
		return 0
	}
	hours := 0
	if match[2] != "" {
		hours, _ = strconv.Atoi(match[2])
	}
	minutes := 0
	if match[4] != "" {
		minutes, _ = strconv.Atoi(match[4])
	}
	return minutes + 60*hours
}

func valdemarsroInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	container := ctx.DOM.Selection("div[itemprop='recipeInstructions']")
	if container == nil {
		return "", true, nil
	}
	lines := []string{}
	container.Find("p").Each(func(_ int, item *goquery.Selection) {
		lines = append(lines, item.Text())
	})
	return strings.Join(lines, "\n"), true, nil
}

func valdemarsroDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	container := ctx.DOM.Selection("div[itemprop='description']")
	if container == nil {
		return "", true, nil
	}
	paragraphs := []string{}
	container.ChildrenFiltered("p").Each(func(_ int, item *goquery.Selection) {
		text := item.Text()
		if strings.Contains(text, " også:") {
			return
		}
		paragraphs = append(paragraphs, strings.TrimSpace(text))
	})
	return strings.Join(paragraphs, "\n"), true, nil
}
