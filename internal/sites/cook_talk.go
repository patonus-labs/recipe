package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// CookTalk ports recipe_scrapers.CookTalk for cook-talk.com.
var cookTalkScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return cookTalkAuthor(ctx), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return cookTalkCategory(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "div.ingredient-label", "ul#zlrecipe-ingredients-list li.ingredient")
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Cook-Talk", true, nil
		},
	},
}

// cookTalkAuthor finds the first author link inside the article content.
func cookTalkAuthor(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.article-content")
	if container == nil {
		return ""
	}
	author := ""
	container.Find("a").EachWithBreak(func(_ int, link *goquery.Selection) bool {
		href, _ := link.Attr("href")
		if strings.Contains(href, "recipe_author") {
			author = normalize.String(link.Text())
			return false
		}
		return true
	})
	return author
}

// cookTalkCategory returns the first category link under the article metadata.
func cookTalkCategory(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	meta := ctx.DOM.Selection("div.article-meta")
	if meta == nil {
		return ""
	}
	category := meta.Find("small.meta-category a").First()
	if category.Length() == 0 {
		return ""
	}
	return normalize.String(category.Text())
}
