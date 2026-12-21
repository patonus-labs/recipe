package sites

import (
	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// HomesickTexan registers homesicktexan.com as a supported site. The page
// publishes a schema.org Recipe with ingredients and instructions, but omits
// the recipe description and category, so those come from the article metadata
// and taxonomy.
var homesickTexanScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category":    homesickTexanCategory,
		"description": homesickTexanDescription,
	},
}

func homesickTexanDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	description := normalize.String(Attr(ctx, `meta[name="description"]`, "content"))
	if description == "" {
		return nil, false, nil
	}
	return description, true, nil
}

func homesickTexanCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	links := ctx.DOM.Selections("article.single-entry .entry-taxonomies .category-links a")
	if links == nil {
		return nil, false, nil
	}
	var categories []string
	seen := map[string]bool{}
	links.Each(func(_ int, link *goquery.Selection) {
		text := normalize.String(link.Text())
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		categories = append(categories, text)
	})
	if len(categories) == 0 {
		return nil, false, nil
	}
	return categories, true, nil
}
