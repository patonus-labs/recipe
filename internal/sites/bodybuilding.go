package sites

import (
	"fmt"
	"strings"
)

// Bodybuilding ports recipe_scrapers.Bodybuilding for bodybuilding.com.
var bodybuildingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return bodybuildingRawText(ctx, "span.bb-recipe-author-name"), true, nil
		},
		"category": func(ctx *Context) (any, bool, error) {
			return bodybuildingCategory(ctx), true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			return bodybuildingDescription(ctx), true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			return bodybuildingImage(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return bodybuildingIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return bodybuildingInstructions(ctx), true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return bodybuildingRawText(ctx, "h1.bb-recipe-headline-title"), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return Minutes(ctx, "div.bb-recipe__meta-time div.bb-recipe__meta-value-text")
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, "div.bb-recipe__meta-servings div.bb-recipe__meta-value-text")
		},
	},
}

// bodybuildingRawText mirrors BeautifulSoup's get_text(): concatenate the
// descendant text nodes without normalizing whitespace.
func bodybuildingRawText(ctx *Context, selector string) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Text(selector)
}

// bodybuildingCategory joins the desktop topic divs with commas, matching
// `",".join(tag.get_text() for tag in ...)`.
func bodybuildingCategory(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.Join(ctx.DOM.Texts("div.bb-recipe__desktop-tags div.bb-recipe__topic"), ",")
}

// bodybuildingDescription mirrors get_text().strip() on the article
// description paragraph.
func bodybuildingDescription(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return strings.TrimSpace(ctx.DOM.Text("p.BBCMS__content--article-description"))
}

// bodybuildingImage returns the first img[src] inside the header image
// container, or an empty value when either element is absent.
func bodybuildingImage(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.bb-recipe-header-image")
	if container == nil {
		return ""
	}
	image := container.Find("img[src]").First()
	if image.Length() == 0 {
		return ""
	}
	src, _ := image.Attr("src")
	return src
}

// bodybuildingIngredients collapses whitespace in every ingredient list item.
func bodybuildingIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	values := ctx.DOM.Texts("ul.bb-recipe__ingredient-list li")
	for i, value := range values {
		values[i] = strings.Join(strings.Fields(value), " ")
	}
	return values
}

// bodybuildingInstructions numbers every direction with its 1-based position,
// matching the upstream counter prefix.
func bodybuildingInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	items := ctx.DOM.Texts("ol.bb-recipe__directions-list li")
	lines := make([]string, 0, len(items))
	for i, item := range items {
		lines = append(lines, fmt.Sprintf("%d. %s", i+1, strings.Join(strings.Fields(item), " ")))
	}
	return strings.Join(lines, "\n")
}
