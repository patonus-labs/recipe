package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// MellosChourico ports recipe_scrapers.MellosChourico for melloschourico.com.
var mellosChouricoScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return normalize.String(Attr(ctx, "meta[itemprop='author']", "content")), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return normalize.String(Text(ctx, "h1.BlogItem-title")), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return mellosChouricoInformationBlocks(ctx, "INGREDIENTS"), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(mellosChouricoInformationBlocks(ctx, "INSTRUCTIONS"), "\n"), true, nil
		},
		"total_time": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}

// mellosChouricoInformationBlocks finds the first h1/h2 whose text contains
// keyword, then reads the items of the next ul or ol in document order.
func mellosChouricoInformationBlocks(ctx *Context, keyword string) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}

	blocks := ctx.DOM.Selections("div.sqs-html-content")
	if blocks == nil {
		return out
	}

	keyword = strings.ToUpper(keyword)
	blocks.EachWithBreak(func(_ int, block *goquery.Selection) bool {
		var heading *goquery.Selection
		block.Find("h1, h2").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
			if strings.Contains(strings.ToUpper(candidate.Text()), keyword) {
				heading = candidate
				return false
			}
			return true
		})
		if heading == nil {
			return true
		}

		for _, tag := range []string{"ul", "ol"} {
			list := mellosChouricoNextTag(ctx, heading, tag)
			if list == nil {
				continue
			}
			list.Find("li").Each(func(_ int, item *goquery.Selection) {
				out = append(out, normalize.String(item.Text()))
			})
			return false
		}
		return false
	})
	return out
}

// mellosChouricoNextTag returns the first element named tag after start in
// document order, matching BeautifulSoup's find_next behavior.
func mellosChouricoNextTag(ctx *Context, start *goquery.Selection, tag string) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil || start == nil || start.Length() == 0 {
		return nil
	}
	startNode := start.Nodes[0]
	seen := false
	var found *goquery.Selection
	ctx.DOM.Selections("*").EachWithBreak(func(_ int, item *goquery.Selection) bool {
		if item.Nodes[0] == startNode {
			seen = true
			return true
		}
		if seen && goquery.NodeName(item) == tag {
			found = item
			return false
		}
		return true
	})
	return found
}
