package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Dishnz ports recipe_scrapers.Dishnz for dish.co.nz.
var dishnzScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": dishnzAuthor,
		"category": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"cuisine": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			text := Text(ctx, "div.article-header__group2 div p")
			if text == "" {
				return nil, true, nil
			}
			return text, true, nil
		},
		"image": func(ctx *Context) (any, bool, error) {
			src := Attr(ctx, `img[itemprop="image"]`, "src")
			if src == "" {
				return nil, true, nil
			}
			return "https://dish.co.nz" + src, true, nil
		},
		"ingredient_groups": dishnzIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return dishnzIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return strings.Join(Texts(ctx, "div.recipe p"), "\n"), true, nil
		},
		"ratings": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "h1"), true, nil
		},
		"total_time": func(*Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": func(ctx *Context) (any, bool, error) {
			return Text(ctx, "div.sub-description-block h2"), true, nil
		},
	},
}

func dishnzAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	author := ctx.DOM.Selection(`span[itemprop="author"] i`)
	if author == nil {
		return nil, true, nil
	}
	return normalize.String(strings.TrimSpace(author.Text())), true, nil
}

// dishnzIngredientNodes iterates the direct children of the single ingredient
// paragraph. Upstream walks the paragraph contents, so <br> separators split
// ingredients into text nodes and <strong> elements start a new group.
func dishnzIngredientNodes(ctx *Context, visit func(*goquery.Selection)) {
	if ctx == nil || ctx.DOM == nil {
		return
	}
	paragraph := ctx.DOM.Selection(`div[itemprop="ingredients"] p`)
	if paragraph == nil {
		return
	}
	paragraph.Contents().Each(func(_ int, child *goquery.Selection) {
		visit(child)
	})
}

func dishnzIngredients(ctx *Context) []string {
	ingredients := []string{}
	dishnzIngredientNodes(ctx, func(child *goquery.Selection) {
		if goquery.NodeName(child) == "strong" {
			return
		}
		text := normalize.String(child.Text())
		if text != "" {
			ingredients = append(ingredients, text)
		}
	})
	return ingredients
}

func dishnzIngredientGroups(ctx *Context) (any, bool, error) {
	groups := []grouping.Group{}
	dishnzIngredientNodes(ctx, func(child *goquery.Selection) {
		if goquery.NodeName(child) == "strong" {
			groups = append(groups, grouping.Group{
				Purpose: normalize.String(child.Text()),
			})
			return
		}
		text := normalize.String(child.Text())
		if text == "" {
			return
		}
		// Upstream indexes output[index] with index starting at -1, so text
		// before the first heading raises IndexError. Keep the fixture-safe
		// equivalent: ignore text that has no group to attach to.
		if len(groups) == 0 {
			return
		}
		groups[len(groups)-1].Ingredients = append(groups[len(groups)-1].Ingredients, text)
	})
	return groups, true, nil
}
