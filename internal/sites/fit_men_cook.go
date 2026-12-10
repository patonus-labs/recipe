package sites

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/normalize"
)

// FitMenCook ports recipe_scrapers.FitMenCook for fitmencook.com.
var fitMenCookScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": func(ctx *Context) (any, bool, error) {
			return fitMenCookCategory(ctx), true, nil
		},
		"ingredients": func(ctx *Context) (any, bool, error) {
			return fitMenCookIngredients(ctx), true, nil
		},
		"instructions": func(ctx *Context) (any, bool, error) {
			return fitMenCookInstructions(ctx), true, nil
		},
		"nutrients": func(ctx *Context) (any, bool, error) {
			return fitMenCookNutrients(ctx), true, nil
		},
		"total_time": fitMenCookTotalTime,
		"yields":     fitMenCookYields,
	},
}

// fitMenCookTextNodes returns the stripped text of every descendant text node,
// mirroring BeautifulSoup's get_text(strip=True) with an optional separator.
func fitMenCookTextNodes(selection *goquery.Selection, separator string) string {
	if selection == nil {
		return ""
	}
	var parts []string
	var walk func(*goquery.Selection)
	walk = func(parent *goquery.Selection) {
		parent.Contents().Each(func(_ int, child *goquery.Selection) {
			switch goquery.NodeName(child) {
			case "#text":
				text := strings.TrimSpace(child.Text())
				if text != "" {
					parts = append(parts, text)
				}
			case "#comment", "script", "style", "noscript":
				return
			default:
				walk(child)
			}
		})
	}
	walk(selection)
	return strings.Join(parts, separator)
}

// fitMenCookCollapseWhitespace mirrors " ".join(text.split()).
func fitMenCookCollapseWhitespace(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func fitMenCookCategory(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	div := ctx.DOM.Selection("div.fmc_grid_cat")
	if div == nil {
		return ""
	}
	categories := make([]string, 0)
	seen := map[string]bool{}
	div.Find("a").Each(func(_ int, link *goquery.Selection) {
		text := fitMenCookTextNodes(link, "")
		if text == "" || seen[text] {
			return
		}
		seen[text] = true
		categories = append(categories, text)
	})
	return strings.Join(categories, ", ")
}

func fitMenCookIngredients(ctx *Context) []string {
	out := make([]string, 0)
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	if parent := ctx.DOM.Selection("div.fmc_ingredients"); parent != nil {
		parent.Find("li").Each(func(_ int, item *goquery.Selection) {
			if item.Find("strong").Length() > 0 {
				return
			}
			text := normalize.String(item.Text())
			if text != "" {
				out = append(out, text)
			}
		})
		return out
	}

	seen := map[string]bool{}
	ctx.DOM.Selections("ul.fmc_instacart_list").Each(func(_ int, list *goquery.Selection) {
		list.ChildrenFiltered("li").Each(func(_ int, item *goquery.Selection) {
			cleaned := item.Clone()
			cleaned.Find("button, .fmc_btn_container, .product_price").Remove()
			text := normalize.String(cleaned.Text())
			if text == "" || utf8.RuneCountInString(text) <= 2 || seen[text] {
				return
			}
			seen[text] = true
			out = append(out, text)
		})
	})
	return out
}

func fitMenCookInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	steps := make([]string, 0)
	if rcSteps := ctx.DOM.Selection("div.rc_steps"); rcSteps != nil {
		rcSteps.Find("li.rc_step").Each(func(_ int, item *goquery.Selection) {
			text := fitMenCookCollapseWhitespace(fitMenCookTextNodes(item, " "))
			if text != "" {
				steps = append(steps, text)
			}
		})
	}
	if len(steps) == 0 {
		if container := ctx.DOM.Selection("div.fmc_recipe_the_content"); container != nil {
			container.Find("div.fmc_step_wrap").Each(func(_ int, step *goquery.Selection) {
				content := step.Find("div.fmc_step_content").First()
				if content.Length() == 0 {
					return
				}
				text := fitMenCookCollapseWhitespace(fitMenCookTextNodes(content, " "))
				if text != "" {
					steps = append(steps, text)
				}
			})
		}
	}
	return strings.Join(steps, "\n")
}

// fitMenCookLeadingNumber splits a nutrient value into its leading number and
// remaining unit, mirroring the upstream digit/dot scan.
func fitMenCookLeadingNumber(value string) (number, unit string) {
	runes := []rune(value)
	i := 0
	for i < len(runes) && (unicode.IsDigit(runes[i]) || runes[i] == '.') {
		i++
	}
	number = string(runes[:i])
	if i < len(runes) {
		unit = strings.TrimSpace(string(runes[i:]))
	}
	if number == "" {
		return value, ""
	}
	return number, unit
}

func fitMenCookNutrients(ctx *Context) map[string]string {
	out := map[string]string{}
	if ctx == nil || ctx.DOM == nil {
		return out
	}
	div := ctx.DOM.Selection("div.fmc_macros")
	if div == nil {
		return out
	}
	mapping := []struct {
		key   string
		field string
	}{
		{"Calories", "calories"},
		{"Cal", "calories"},
		{"Protein", "proteinContent"},
		{"Fats", "fatContent"},
		{"Fat", "fatContent"},
		{"Carbs", "carbohydrateContent"},
		{"Carbohydrates", "carbohydrateContent"},
		{"Fiber", "fiberContent"},
		{"Sodium", "sodiumContent"},
		{"Sugar", "sugarContent"},
	}
	div.Find("div.fmc_macro").Each(func(_ int, item *goquery.Selection) {
		span := item.Find("span").First()
		if span.Length() == 0 {
			return
		}
		rawValue := strings.TrimSpace(fitMenCookTextNodes(span, ""))
		number, unit := fitMenCookLeadingNumber(rawValue)
		label := strings.TrimSpace(strings.ReplaceAll(fitMenCookTextNodes(item, ""), rawValue, ""))
		for _, entry := range mapping {
			if !strings.Contains(label, entry.key) {
				continue
			}
			if entry.field == "calories" {
				out[entry.field] = number
			} else {
				value := strings.TrimSpace(number + " " + unit)
				if value == number {
					out[entry.field] = number
				} else {
					out[entry.field] = value
				}
			}
			break
		}
	})
	return out
}

func fitMenCookTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	total := ctx.DOM.Selection("div.fmc_total")
	if total == nil {
		return nil, true, nil
	}
	amount := total.Find("span.fmc_amount").First()
	if amount.Length() == 0 {
		return nil, true, nil
	}
	minutes, ok, err := normalize.Minutes(strings.TrimSpace(amount.Text()))
	if err != nil {
		return nil, true, err
	}
	if !ok {
		return nil, true, nil
	}
	return minutes, true, nil
}

func fitMenCookIsDigits(word string) bool {
	if word == "" {
		return false
	}
	for _, r := range word {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func fitMenCookYields(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	if div := ctx.DOM.Selection("div.fmc_nos"); div != nil {
		if span := div.Find("span").First(); span.Length() > 0 {
			value, err := normalize.Yields(fitMenCookTextNodes(span, "") + " servings")
			if err != nil {
				return nil, true, err
			}
			return value, true, nil
		}
	}
	var result any
	found := false
	var parseErr error
	ctx.DOM.Selections("h4").EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		rawYield := fitMenCookTextNodes(heading, "")
		for word := range strings.FieldsSeq(rawYield) {
			if !fitMenCookIsDigits(word) {
				continue
			}
			value, err := normalize.Yields(word + " servings")
			if err != nil {
				parseErr = err
				return false
			}
			result = value
			found = true
			return false
		}
		return true
	})
	if parseErr != nil {
		return nil, true, parseErr
	}
	if !found {
		return nil, true, nil
	}
	return result, true, nil
}
