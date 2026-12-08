package sites

import (
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var goodHousekeepingStepPattern = regexp.MustCompile(`Step \d+`)

var goodHousekeepingNutrientPatterns = []struct {
	key     string
	pattern *regexp.Regexp
}{
	{"calories", regexp.MustCompile(`Calories`)},
	{"fatContent", regexp.MustCompile(`(Total )?[Ff]at`)},
	{"saturatedFatContent", regexp.MustCompile(`(Saturates|Sat(urated)? fat)`)},
	{"sugarContent", regexp.MustCompile(`(Total )?[Ss]ugars`)},
	{"carbohydrateContent", regexp.MustCompile(`(Total )?[Cc]arbs`)},
	{"proteinContent", regexp.MustCompile(`Protein`)},
	{"fiberContent", regexp.MustCompile(`Fib(er|re)`)},
}

// GoodHousekeeping ports recipe_scrapers.GoodHousekeeping for
// goodhousekeeping.com.
// Implemented fields: host, ingredient_groups, instructions, keywords, nutrients
var goodHousekeepingScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"ingredient_groups": func(ctx *Context) (any, bool, error) {
			return Grouped(ctx, ".ingredients-body h3", ".ingredient-lists li")
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return goodHousekeepingInstructions(ctx), true, nil
		},
		"keywords": func(ctx *Context) (any, bool, error) {
			return goodHousekeepingKeywords(ctx), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return goodHousekeepingNutrients(ctx), true, nil
		},
	},
}

func goodHousekeepingInstructions(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	directions := ctx.DOM.Selection("ul.directions")
	if directions == nil {
		return nil
	}
	items := directions.Find("p")
	if items.Length() == 0 {
		firstItem := directions.ChildrenFiltered("li").First()
		if firstItem.Length() == 0 {
			return ""
		}
		items = firstItem.Find("li")
	}
	out := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		text := normalize.String(goodHousekeepingRawText(item))
		text = goodHousekeepingStepPattern.ReplaceAllString(text, "")
		out = append(out, strings.TrimSpace(text))
	})
	return strings.Join(out, "\n")
}

func goodHousekeepingNutrients(ctx *Context) map[string]string {
	out := map[string]string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	body := ctx.DOM.Selection(".recipe-body-content")
	if body == nil {
		return out
	}
	nodes := ctx.DOM.TextNodes(body)
	for _, nutrient := range goodHousekeepingNutrientPatterns {
		if value, ok := goodHousekeepingFindNutrient(nodes, nutrient.pattern); ok {
			out[nutrient.key] = value
		}
	}
	return out
}

// goodHousekeepingFindNutrient mirrors _find_nutrient: find the first text
// node matching prefix, remove the first match, then strip leading colons and
// surrounding whitespace.
func goodHousekeepingFindNutrient(nodes []string, pattern *regexp.Regexp) (string, bool) {
	for _, node := range nodes {
		location := pattern.FindStringIndex(node)
		if location == nil {
			continue
		}
		value := node[:location[0]] + node[location[1]:]
		value = strings.TrimLeft(value, ":")
		return strings.TrimSpace(value), true
	}
	return "", false
}

func goodHousekeepingKeywords(ctx *Context) []string {
	out := []string{}
	if ctx == nil || ctx.Schema == nil {
		return out
	}
	keywords, err := ctx.Schema.Keywords()
	if err != nil {
		return out
	}
	for _, keyword := range keywords {
		if strings.Contains(keyword, ": ") {
			continue
		}
		out = append(out, keyword)
	}
	return out
}

// goodHousekeepingRawText mirrors BeautifulSoup's get_text() (no separator and
// no stripping), which skips style and script contents.
func goodHousekeepingRawText(selection *goquery.Selection) string {
	var b strings.Builder
	goodHousekeepingWalkText(selection, func(text string) {
		b.WriteString(text)
	})
	return b.String()
}

func goodHousekeepingWalkText(selection *goquery.Selection, visit func(string)) {
	if selection == nil {
		return
	}
	selection.Contents().Each(func(_ int, child *goquery.Selection) {
		switch goquery.NodeName(child) {
		case "#text":
			visit(child.Text())
		case "#comment", "script", "style", "template":
			return
		default:
			goodHousekeepingWalkText(child, visit)
		}
	})
}
