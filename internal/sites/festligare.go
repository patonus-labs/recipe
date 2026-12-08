package sites

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// Festligare ports recipe_scrapers.Festligare for festligare.se.
// Hosts: festligare.se
// Implemented fields: category, ingredient_groups, ingredients, instructions,
// keywords, ratings, ratings_count, yields
var festligareScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": func(ctx *Context) (any, bool, error) {
			return festligareCategory(ctx), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(
				ctx,
				".ArticleContent .Recipe-ingredientsContent h4",
				`.ArticleContent li[itemprop="recipeIngredient"]`,
			)
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return festligareIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return festligareInstructions(ctx), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return festligareKeywords(ctx), true, nil
		},
		"ratings":       festligareRatings,
		"ratings_count": festligareRatingsCount,
		"yields":        festligareYields,
	},
}

func festligareCategory(ctx *Context) string {
	if ctx != nil && ctx.Schema != nil {
		if category, err := ctx.Schema.Category(); err == nil && category != "" {
			return category
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection(`[itemtype="https://schema.org/BreadcrumbList"]`)
	if container == nil {
		return ""
	}
	items := container.Find(`[itemtype="https://schema.org/ListItem"]`)
	if items != nil && items.Length() > 1 {
		return normalize.String(items.Eq(items.Length() - 2).Text())
	}
	return ""
}

func festligareKeywords(ctx *Context) []string {
	if ctx != nil && ctx.Schema != nil {
		if keywords, err := ctx.Schema.Keywords(); err == nil && len(keywords) > 0 {
			return keywords
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	container := ctx.DOM.Selection(".ArticleContent-categories")
	if container == nil {
		return []string{}
	}
	items := container.Find(".ArticleContent-categoryItem")
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func festligareYields(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.Yields(); err == nil && value != "" {
			return value, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	details := ctx.DOM.Selections(".Hero-detailsItem")
	var value string
	found := false
	var missingValue bool
	if details != nil {
		details.EachWithBreak(func(_ int, detail *goquery.Selection) bool {
			title := detail.Find(".Hero-detailsItemTitle").First()
			if title.Length() == 0 || title.Text() != "Antal" {
				return true
			}
			valueElement := detail.Find(".Hero-detailsItemValue").First()
			if valueElement.Length() == 0 {
				missingValue = true
				found = true
				return false
			}
			value = valueElement.Text()
			found = true
			return false
		})
	}
	if missingValue {
		return nil, true, errors.New("festligare: yields value not found")
	}
	if !found {
		return nil, true, nil
	}
	yields, err := normalize.Yields(value)
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

func festligareIngredients(ctx *Context) []string {
	if ctx != nil && ctx.Schema != nil {
		if ingredients := ctx.Schema.Ingredients(); len(ingredients) > 0 {
			return ingredients
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return []string{}
	}
	container := ctx.DOM.Selection(".Recipe-ingredientsContent")
	if container == nil {
		return []string{}
	}
	items := container.Find(`[itemprop="recipeIngredient"]`)
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		out = append(out, normalize.String(item.Text()))
	})
	return out
}

func festligareInstructions(ctx *Context) string {
	if ctx != nil && ctx.Schema != nil {
		if instructions := ctx.Schema.Instructions(); instructions != "" {
			return instructions
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection(`[itemprop="recipeInstructions"]`)
	if container == nil {
		return ""
	}
	steps := container.Find(`[itemtype="http://schema.org/HowToStep"]`)
	out := make([]string, 0, steps.Length())
	steps.Each(func(_ int, step *goquery.Selection) {
		out = append(out, normalize.String(step.Text()))
	})
	return strings.Join(out, "\n")
}

func festligareRatings(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if rating, err := ctx.Schema.Ratings(); err == nil {
			return rating, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	tag := ctx.DOM.Selection(`[itemprop="ratingValue"]`)
	if tag == nil {
		return nil, true, nil
	}
	value, err := strconv.ParseFloat(tag.AttrOr("content", ""), 64)
	if err != nil {
		return nil, true, err
	}
	return math.RoundToEven(value*100) / 100, true, nil
}

func festligareRatingsCount(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if count, err := ctx.Schema.RatingsCount(); err == nil {
			return count, true, nil
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	tag := ctx.DOM.Selection(`[itemprop="reviewCount"]`)
	if tag == nil {
		return nil, true, nil
	}
	value, err := strconv.ParseFloat(tag.AttrOr("content", ""), 64)
	if err != nil {
		return nil, true, err
	}
	return int(value), true, nil
}
