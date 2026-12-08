package sites

import (
	"errors"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var chefniniYieldPattern = regexp.MustCompile(`^Pour (\d+)`)

// Chefnini ports recipe_scrapers.Chefnini for chefnini.com.
var chefniniScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return "chefNini", true, nil
		},
		"cuisine": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
		"description": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.DOM == nil || ctx.DOM.Selection(`p[itemprop="description"]`) == nil {
				return nil, true, errors.New("chefnini: description not found")
			}
			return Text(ctx, `p[itemprop="description"]`), true, nil
		},
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, "p strong", `li[itemprop='ingredients']`)
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return Texts(ctx, `li[itemprop="ingredients"]`), true, nil
		},
		"instructions": chefniniInstructions,
		"title":        chefniniTitle,
		"total_time": func(ctx *Context) (any, bool, error) {
			return nil, true, nil
		},
		"yields": chefniniYields,
	},
}

// chefniniTitle strips the site-name suffix from the document title.
func chefniniTitle(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	title := strings.TrimSpace(ctx.DOM.Text("title"))
	title = strings.TrimSuffix(title, " - chefNini")
	return normalize.String(strings.TrimRight(title, " \t\r\n")), true, nil
}

// chefniniYields turns "Pour 2 personnes :" into "2 servings".
func chefniniYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	matches := chefniniYieldPattern.FindStringSubmatch(ctx.DOM.Text(`h3[itemprop="recipeYield"]`))
	if matches == nil {
		return nil, true, errors.New("chefnini: recipe yield not found")
	}
	return matches[1] + " servings", true, nil
}

// chefniniInstructions joins the non-empty direct children of the instructions
// container, mirroring BeautifulSoup's children iteration.
func chefniniInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	container := ctx.DOM.Selection(`div[itemprop="recipeInstructions"]`)
	if container == nil {
		return nil, true, errors.New("chefnini: instructions not found")
	}
	lines := []string{}
	container.Contents().Each(func(_ int, child *goquery.Selection) {
		if strings.TrimSpace(child.Text()) == "" {
			return
		}
		lines = append(lines, child.Text())
	})
	return strings.Join(lines, "\n"), true, nil
}
