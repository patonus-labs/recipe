//nolint:nilerr // schema/parse errors map to unavailable values
package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// GroupRecipes ports recipe_scrapers.GroupRecipes for grouprecipes.com.
var groupRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return Text(ctx, ".thecook a.usr"), true, nil
		},
		"category":    groupRecipesCategory,
		"description": groupRecipesDescription,
		"image": func(ctx *Context) (any, bool, error) {
			return Attr(ctx, ".photos img.photo", "src"), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return groupRecipesIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return groupRecipesInstructions(ctx), true, nil
		},
		"site_name": func(ctx *Context) (any, bool, error) {
			return "Group Recipes", true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "title"), true, nil
		},
		"total_time": groupRecipesTotalTime,
		"yields": func(ctx *Context) (any, bool, error) {
			return Yields(ctx, ".details li.servings")
		},
	},
}

func groupRecipesCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	tags := []string{}
	ctx.DOM.Selections(".tags_text li").Each(func(_ int, tag *goquery.Selection) {
		tags = append(tags, tag.Text())
	})
	return strings.Join(tags, ", "), true, nil
}

// groupRecipesDescription ports the upstream first stripped string in the
// first .details paragraph.
func groupRecipesDescription(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	paragraph := ctx.DOM.Selection(".details p")
	if paragraph == nil {
		return "", true, nil
	}
	for _, text := range ctx.DOM.TextNodes(paragraph) {
		if stripped := strings.TrimSpace(text); stripped != "" {
			return normalize.String(stripped), true, nil
		}
	}
	return "", true, nil
}

func groupRecipesTotalTime(ctx *Context) (any, bool, error) {
	raw := Attr(ctx, "strong.cooktime span.value-title", "title")
	if raw == "" {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(strings.TrimSpace(raw))
	if err != nil || !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func groupRecipesIngredients(ctx *Context) []string {
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	ingredients := []string{}
	ctx.DOM.Selections(".ingredients ul li").Each(func(_ int, item *goquery.Selection) {
		link := item.Find("a.to_list").First()
		if link.Length() == 0 {
			return
		}
		rel, ok := link.Attr("rel")
		if !ok {
			return
		}
		// BeautifulSoup exposes rel as a multi-valued attribute; upstream
		// rejoins it with single spaces.
		ingredients = append(ingredients, strings.Join(strings.Fields(rel), " "))
	})
	return ingredients
}

func groupRecipesInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := []string{}
	ctx.DOM.Selections(".instructions li").Each(func(_ int, item *goquery.Selection) {
		steps = append(steps, item.Text())
	})
	return strings.Join(steps, "\n")
}
