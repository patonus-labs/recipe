package sites

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/PuerkitoBio/goquery"
)

var (
	receitasNestleBRTimePattern = regexp.MustCompile(`[0-9]+`)
	receitasNestleBRStepPrefix  = regexp.MustCompile(`^\p{Nd}+\.`)
)

// ReceitasNestleBR ports recipe_scrapers.ReceitasNestleBR for
// receitasnestle.com.br.
var receitasNestleBRScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return receitasNestleBRInstructions(ctx), true, nil
		},
		"ratings": func(ctx *Context) (any, bool, error) {
			return receitasNestleBRRatings(ctx), true, nil
		},
		"total_time": func(ctx *Context) (any, bool, error) {
			return receitasNestleBRTotalTime(ctx), true, nil
		},
	},
}

func receitasNestleBRTotalTime(ctx *Context) any {
	if ctx != nil && ctx.Schema != nil {
		if value, err := ctx.Schema.TotalTime(); err == nil {
			return value
		}
	}
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	container := ctx.DOM.Selection("div.recipeDetail__infoItem--time")
	if container == nil {
		return nil
	}
	match := receitasNestleBRTimePattern.FindString(receitasNestleBRStrippedText(container))
	if match == "" {
		return nil
	}
	value, err := strconv.Atoi(match)
	if err != nil {
		return nil
	}
	return value
}

func receitasNestleBRInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	container := ctx.DOM.Selection("div.recipeDetail__steps")
	if container == nil {
		return ""
	}
	items := container.Find("li")
	parts := make([]string, 0, items.Length())
	items.Each(func(_ int, item *goquery.Selection) {
		content := item.Find("div").First()
		if content.Length() == 0 {
			return
		}
		instruction := strings.TrimSpace(content.Text())
		instruction = receitasNestleBRStepPrefix.ReplaceAllString(instruction, "")
		instruction = strings.TrimLeftFunc(instruction, unicode.IsSpace)
		parts = append(parts, instruction)
	})
	return strings.Join(parts, "\n")
}

func receitasNestleBRRatings(ctx *Context) any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	rating := ctx.DOM.Selection("div.rating")
	if rating == nil {
		return nil
	}
	stars := rating.Find("div.stars").First()
	if stars.Length() == 0 {
		return nil
	}
	classes, _ := stars.Attr("class")
	for _, class := range strings.Fields(classes) {
		if !strings.HasPrefix(class, "stars--") {
			continue
		}
		segments := strings.Split(class, "--")
		value := segments[len(segments)-1]
		if value == "" {
			continue
		}
		allDigits := true
		for _, r := range value {
			if r < '0' || r > '9' {
				allDigits = false
				break
			}
		}
		if !allDigits {
			continue
		}
		number, err := strconv.Atoi(value)
		if err == nil && number > 0 {
			return number
		}
	}
	return nil
}

// receitasNestleBRStrippedText mirrors "".join(element.stripped_strings).
func receitasNestleBRStrippedText(selection *goquery.Selection) string {
	if selection == nil {
		return ""
	}
	var parts []string
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		node.Contents().Each(func(_ int, child *goquery.Selection) {
			if goquery.NodeName(child) == "#text" {
				if text := strings.TrimSpace(child.Text()); text != "" {
					parts = append(parts, text)
				}
				return
			}
			walk(child)
		})
	}
	walk(selection)
	return strings.Join(parts, "")
}
