package sites

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// AfghanKitchenRecipes ports recipe_scrapers.AfghanKitchenRecipes for
// afghankitchenrecipes.com.
var afghanKitchenRecipesScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       afghanKitchenRecipesAuthor,
		"ingredients":  afghanKitchenRecipesIngredients,
		"instructions": afghanKitchenRecipesInstructions,
		"ratings":      afghanKitchenRecipesRatings,
		"site_name": func(*Context) (any, bool, error) {
			return "Afghan Kitchen Recipes", true, nil
		},
		"total_time": afghanKitchenRecipesTotalTime,
		"yields":     afghanKitchenRecipesYields,
	},
}

func afghanKitchenRecipesAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	givenName := ctx.DOM.Selection("h5.given-name")
	if givenName == nil {
		return nil, true, nil
	}
	link := givenName.Find(`a[rel~="author"]`).First()
	if link.Length() == 0 {
		return nil, true, normalize.ErrElementNotFound
	}
	return link.Text(), true, nil
}

func afghanKitchenRecipesTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	readyIn := ctx.DOM.Selection("li.ready-in")
	if readyIn == nil {
		return nil, true, nil
	}
	value := readyIn.Find("span.value").First()
	if value.Length() == 0 {
		return nil, true, normalize.ErrElementNotFound
	}
	text := value.Text()
	if text == "" || !strings.HasSuffix(text, "h") {
		return nil, true, nil
	}
	body := ""
	if len(text) >= 2 {
		body = text[:len(text)-2]
	}
	parts := strings.Split(body, ":")
	if len(parts) != 2 {
		return nil, true, errors.New("afghankitchenrecipes: unexpected ready-in format")
	}
	hours, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return nil, true, err
	}
	minutes, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return nil, true, err
	}
	return hours*60 + minutes, true, nil
}

func afghanKitchenRecipesYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	servings := ctx.DOM.Selection("li.servings")
	if servings == nil {
		return nil, true, nil
	}
	yields, err := normalize.Yields(servings.Text())
	if err != nil {
		return nil, true, err
	}
	return yields, true, nil
}

func afghanKitchenRecipesIngredients(ctx *Context) (any, bool, error) {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return out, true, nil
	}
	elements := ctx.DOM.Selections("li.ingredient")
	if elements == nil {
		return out, true, nil
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		if text := element.Text(); text != "" {
			out = append(out, text)
		}
	})
	return out, true, nil
}

func afghanKitchenRecipesInstructions(ctx *Context) (any, bool, error) {
	out := []string{}
	if ctx == nil || ctx.DOM == nil {
		return "", true, nil
	}
	elements := ctx.DOM.Selections("p.instructions")
	if elements == nil {
		return "", true, nil
	}
	elements.Each(func(_ int, element *goquery.Selection) {
		if text := element.Text(); text != "" {
			out = append(out, strings.TrimSpace(text))
		}
	})
	return strings.Join(out, "\n"), true, nil
}

func afghanKitchenRecipesRatings(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, true, nil
	}
	rating := ctx.DOM.Selection(`meta[itemprop="ratingValue"]`)
	if rating == nil {
		return nil, true, nil
	}
	content, _ := rating.Attr("content")
	if content == "" {
		return nil, true, nil
	}
	value, err := strconv.ParseFloat(content, 64)
	if err != nil {
		return nil, true, err
	}
	return math.Round(value*100) / 100, true, nil
}
