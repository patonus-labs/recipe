package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// TastingHistory ports recipe_scrapers.TastingHistory for tastinghistory.com.
var tastingHistoryScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(*Context) (any, bool, error) {
			return "Max Miller", true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return tastingHistoryCategory(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return tastingHistoryDescription(ctx), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return tastingHistoryImage(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				"div.sqs-col-4.span-4 .sqs-block-markdown .sqs-block-content p",
				"div.sqs-col-4.span-4 .sqs-block-content li",
			)
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return tastingHistoryIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return tastingHistoryInstructions(ctx), true, nil
		},
		"site_name": func(*Context) (any, bool, error) {
			return "Tasting History", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return tastingHistoryTitle(ctx), true, nil
		},
		"total_time": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
	},
}

func tastingHistoryCategory(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	tags := ctx.DOM.Selections("a.blog-item-tag")
	if tags == nil || tags.Length() == 0 {
		return nil
	}
	out := make([]string, 0, tags.Length())
	tags.Each(func(_ int, tag *goquery.Selection) {
		out = append(out, strings.TrimSpace(tag.Text()))
	})
	return strings.Join(out, ", ")
}

func tastingHistoryDescription(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	meta := ctx.DOM.Selection("meta[property='og:description']")
	if meta == nil {
		return nil
	}
	if value, ok := meta.Attr("content"); ok {
		return value
	}
	return nil
}

func tastingHistoryImage(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	image := ctx.DOM.Selection("img[data-image]")
	if image == nil {
		return nil
	}
	if value, ok := image.Attr("data-image"); ok {
		return value
	}
	return nil
}

func tastingHistoryTitle(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	heading := ctx.DOM.Selection("h1")
	if heading == nil {
		return nil
	}
	return heading.Text()
}

func tastingHistoryIngredients(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	lists := ctx.DOM.Selections("div.sqs-col-4.span-4 .sqs-block-content ul")
	if lists == nil {
		return out
	}
	lists.Each(func(_ int, list *goquery.Selection) {
		list.Find("li").Each(func(_ int, item *goquery.Selection) {
			out = append(out, strings.TrimSpace(item.Text()))
		})
	})
	return out
}

func tastingHistoryInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	list := ctx.DOM.Selection("div.sqs-col-8.span-8 .sqs-block-content ol")
	if list == nil {
		return ""
	}
	out := []string{}
	list.Find("li").Each(func(_ int, item *goquery.Selection) {
		out = append(out, strings.TrimSpace(item.Text()))
	})
	return strings.Join(out, "\n")
}
