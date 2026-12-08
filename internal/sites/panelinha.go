package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var panelinhaScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"total_time": panelinhaTotalTime,
		"yields":     panelinhaYields,
	},
}

var panelinhaYieldNumber = regexp.MustCompile(`\p{Nd}+`)

func panelinhaYields(ctx *Context) (any, bool, error) {
	text := Attr(ctx, "main", "data-item-p-yield")
	if text == "" {
		return nil, true, nil
	}
	number := panelinhaYieldNumber.FindString(text)
	if number == "" {
		return nil, true, nil
	}
	value, err := normalize.Yields(number)
	if err != nil {
		return nil, true, err
	}
	return value, true, nil
}

func panelinhaTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	nodes := ctx.DOM.Selections("dt")
	if nodes == nil {
		return nil, true, nil
	}
	text := ""
	found := false
	nodes.EachWithBreak(func(_ int, node *goquery.Selection) bool {
		if strings.TrimSpace(node.Text()) != "Tempo de preparo" {
			return true
		}
		value := node.NextFiltered("dd").First()
		if value.Length() == 0 {
			return true
		}
		text = value.Text()
		found = true
		return false
	})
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
