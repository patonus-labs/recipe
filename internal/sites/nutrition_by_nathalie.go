package sites

import (
	"errors"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// NutritionByNathalie ports recipe_scrapers.NutritionByNathalie for
// nutritionbynathalie.com.
// Implemented fields: host, image, ingredients, instructions, ratings, title
var nutritionByNathalieScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"image": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return nil, true, nil
			}
			image := ctx.DOM.Selection(`img[id^="innercomp_"]`)
			if image == nil {
				return nil, true, nil
			}
			src, _ := image.Attr("src")
			return src, true, nil
		},
		"ingredients": nutritionByNathalieIngredients,
		"instructions": func(ctx *Context) (any, bool, error) {
			return nutritionByNathalieInstructions(ctx), true, nil
		},
		"ratings": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
		"title": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil {
				return "", true, nil
			}
			return ctx.DOM.Text("h1"), true, nil
		},
	},
}

var (
	nutritionByNathalieIngredientsPattern = regexp.MustCompile("Ingredients:")
	nutritionByNathalieDirectionsPattern  = regexp.MustCompile("Directions:")
	errNutritionByNathalieEmptyParagraph  = errors.New("nutritionbynathalie: empty ingredient paragraph")
)

const nutritionByNathalieBulletCharacterOrd = 8226

// nutritionByNathalieTextParent returns the parent element of the first text
// node matching pattern in document order. It mirrors soup.find(string=...)
// followed by find_parent("div").
func nutritionByNathalieTextParent(ctx *Context, pattern *regexp.Regexp) *goquery.Selection {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	root := ctx.DOM.Selections("html").First()
	if root.Length() == 0 {
		root = ctx.DOM.Selections("body").First()
	}
	if root.Length() == 0 {
		return nil
	}
	var element *goquery.Selection
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		if element != nil {
			return
		}
		node.Contents().EachWithBreak(func(_ int, child *goquery.Selection) bool {
			if element != nil {
				return false
			}
			if goquery.NodeName(child) == "#text" {
				if pattern.MatchString(child.Text()) {
					element = node
					return false
				}
				return true
			}
			walk(child)
			return element == nil
		})
	}
	walk(root)
	return element
}

func nutritionByNathalieNearestDiv(element *goquery.Selection) *goquery.Selection {
	for node := element; node != nil && node.Length() > 0; node = node.Parent() {
		if goquery.NodeName(node) == "div" {
			return node
		}
	}
	return nil
}

func nutritionByNathalieIngredients(ctx *Context) (any, bool, error) {
	out := []string{}
	element := nutritionByNathalieTextParent(ctx, nutritionByNathalieIngredientsPattern)
	parent := nutritionByNathalieNearestDiv(element)
	if parent == nil {
		return out, true, nil
	}
	paragraphs := parent.Find("p")
	var firstErr error
	paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
		if firstErr != nil {
			return
		}
		ingredient := paragraph.Text()
		runes := []rune(ingredient)
		if len(runes) == 0 {
			firstErr = errNutritionByNathalieEmptyParagraph
			return
		}
		if int(runes[0]) != nutritionByNathalieBulletCharacterOrd {
			return
		}
		if len(runes) < 2 {
			out = append(out, "")
			return
		}
		out = append(out, string(runes[2:]))
	})
	if firstErr != nil {
		return nil, true, firstErr
	}
	return out, true, nil
}

func nutritionByNathalieInstructions(ctx *Context) string {
	element := nutritionByNathalieTextParent(ctx, nutritionByNathalieDirectionsPattern)
	parent := nutritionByNathalieNearestDiv(element)
	if parent == nil {
		return ""
	}
	items := parent.Find("li")
	steps := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		steps = append(steps, normalize.String(item.Text()))
	})
	return strings.Join(steps, "\n")
}
