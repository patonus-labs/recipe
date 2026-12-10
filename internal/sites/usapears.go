package sites

import (
	"errors"
	"math"
	"regexp"
	"strconv"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/grouping"
	"github.com/patonus-labs/recipe/internal/normalize"
)

const usaPearsIngredientSelector = `li[itemprop="ingredients"]:not(:has(strong))`

var (
	usaPearsNutrientLabel = regexp.MustCompile(`^<strong>(.+): </strong>`)
	usaPearsStarPattern   = regexp.MustCompile(`(\d+)-star\.svg`)
)

// uSAPearsScraper ports recipe_scrapers.USAPears for usapears.org.
var uSAPearsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":            usaPearsAuthor,
		"ingredient_groups": usaPearsIngredientGroups,
		"ingredients": func(ctx *Context) (any, bool, error) {
			return usaPearsIngredients(ctx), true, nil
		},
		"nutrients": usaPearsNutrients,
		"ratings":   usaPearsRatings,
		// Upstream schema data has empty prepTime/cookTime strings.
		"prep_time":  func(ctx *Context) (any, bool, error) { return nil, true, nil },
		"cook_time":  func(ctx *Context) (any, bool, error) { return nil, true, nil },
		"total_time": usaPearsTotalTime,
	},
}

// usaPearsAuthor prefers the schema author, then the site's Twitter meta
// fallback that is only used when the label says "Written by".
func usaPearsAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	if ctx.Schema != nil {
		if author, err := ctx.Schema.Author(); err == nil && author != "" {
			return author, true, nil
		}
	}
	content := Attr(ctx, `meta[name="twitter:data1"]`, "content")
	label := Attr(ctx, `meta[name="twitter:label1"]`, "content")
	if content != "" && label == "Written by" {
		return content, true, nil
	}
	return "", true, nil
}

func usaPearsIngredients(ctx *Context) []string {
	return Texts(ctx, usaPearsIngredientSelector)
}

// usaPearsIngredientGroups groups the site's own ingredient list with its
// bold group headings.
func usaPearsIngredientGroups(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	groups, err := grouping.WithSelectorsDocument(
		usaPearsIngredients(ctx),
		ctx.DOM,
		`li[itemprop="ingredients"] strong`,
		usaPearsIngredientSelector,
	)
	if err != nil {
		return nil, true, err
	}
	return groups, true, nil
}

// usaPearsNutrients ports the nutrition list parser, including the redundant
// "<strong>Label: </strong>" prefix removal and the legacy key corrections.
func usaPearsNutrients(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	container := ctx.DOM.Selection(`ul[itemprop="nutrition"]`)
	if container == nil {
		// Upstream raises ElementNotFoundInHtml when the nutrition list is absent.
		return nil, true, errors.New("usapears: nutrition container not found")
	}

	results := map[string]string{}
	container.Find("li[itemprop]").Each(func(_ int, item *goquery.Selection) {
		nutrient, ok := item.Attr("itemprop")
		if !ok {
			return
		}
		content := usaPearsChildrenHTML(item)
		if usaPearsNutrientLabel.MatchString(content) {
			content = usaPearsNutrientLabel.ReplaceAllString(content, "")
		}
		results[nutrient] = content
	})

	corrections := [][2]string{
		{"carbohydrates", "carbohydrateContent"},
		{"protein", "proteinContent"},
		{"fat", "fatContent"},
	}
	for _, correction := range corrections {
		if value, ok := results[correction[0]]; ok {
			delete(results, correction[0])
			results[correction[1]] = value
		}
	}
	return results, true, nil
}

// usaPearsChildrenHTML mirrors `"".join(str(elem) for elem in item.children)`
// by keeping direct text nodes as text and serializing child elements.
func usaPearsChildrenHTML(selection *goquery.Selection) string {
	var out []byte
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		if goquery.NodeName(child) == "#text" {
			out = append(out, child.Text()...)
			return
		}
		serialized, err := goquery.OuterHtml(child)
		if err != nil {
			return
		}
		out = append(out, serialized...)
	})
	return string(out)
}

// usaPearsRatings averages the numeric star ratings. Elements without a
// parseable star image still count toward the divisor, like upstream.
func usaPearsRatings(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	elements := ctx.DOM.Selections("p.comment-rating")
	if elements == nil || elements.Length() == 0 {
		return nil, true, nil
	}

	total := 0
	count := elements.Length()
	elements.Each(func(_ int, element *goquery.Selection) {
		img := element.Find("img[src]").First()
		if img.Length() == 0 {
			return
		}
		src, _ := img.Attr("src")
		match := usaPearsStarPattern.FindStringSubmatch(src)
		if match == nil {
			return
		}
		value, err := strconv.Atoi(match[1])
		if err == nil {
			total += value
		}
	})
	return math.RoundToEven(float64(total)/float64(count)*100) / 100, true, nil
}

// usaPearsTotalTime adds the prep and cook legends only. The value lookup
// starts from each legend's parent, matching upstream's `legend.parent.find`.
func usaPearsTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	total := 0
	legends := ctx.DOM.Selections("div.recipe-legend")
	if legends == nil {
		return total, true, nil
	}
	legends.Each(func(_ int, legend *goquery.Selection) {
		text := legend.Text()
		if text != "Prep Time" && text != "Cook Time" {
			return
		}
		value := legend.Parent().Find("div.recipe-value-data").First()
		if value.Length() == 0 {
			return
		}
		minutes, ok, err := normalize.Minutes(value.Text())
		if err == nil && ok {
			total += minutes
		}
	})
	return total, true, nil
}
