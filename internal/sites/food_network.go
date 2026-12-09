package sites

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"

	"github.com/patonus-labs/recipe/internal/normalize"
)

var foodNetworkScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author": func(ctx *Context) (any, bool, error) {
			return foodNetworkAuthor(ctx), true, nil
		},
		"instructions": foodNetworkInstructions,
		"site_name": func(ctx *Context) (any, bool, error) {
			return foodNetworkSiteName(ctx), true, nil
		},
	},
}

func foodNetworkAuthor(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	if raw := ctx.Schema.Raw(); raw != nil {
		if notice, ok := raw["copyrightNotice"].(string); ok && notice != "" {
			return notice
		}
	}
	author, _ := ctx.Schema.Author()
	return author
}

func foodNetworkSiteName(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	author, _ := ctx.Schema.Author()
	return author
}

type foodNetworkPage struct {
	Props struct {
		Resource struct {
			Instructions struct {
				MethodLegacy string `json:"method_legacy"`
				MethodSteps  any    `json:"method_steps"`
			} `json:"instructions"`
		} `json:"resource"`
	} `json:"props"`
}

var (
	foodNetworkBreak = regexp.MustCompile(`(?i)<br\s*/?>`)
	foodNetworkTag   = regexp.MustCompile(`<[^>]*>`)
	foodNetworkStep  = regexp.MustCompile(`^\s*\d+[\).:\-]\s*`)
)

// foodNetworkInstructions reads the legacy method payload embedded in the
// page's escaped JSON data. The visible page does not render these steps, so
// the schema scraper cannot see them.
func foodNetworkInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	app := ctx.DOM.Selection("#app")
	if app == nil {
		return nil, false, nil
	}
	raw, _ := app.Attr("data-page")
	if raw == "" {
		return nil, false, nil
	}
	var page foodNetworkPage
	if err := json.Unmarshal([]byte(html.UnescapeString(raw)), &page); err != nil {
		return nil, false, nil //nolint:nilerr // a malformed payload is simply unavailable
	}
	legacy := page.Props.Resource.Instructions.MethodLegacy
	if legacy == "" {
		return nil, false, nil
	}
	steps := foodNetworkLegacySteps(legacy)
	if len(steps) == 0 {
		return nil, false, nil
	}
	return strings.Join(steps, "\n"), true, nil
}

func foodNetworkLegacySteps(value string) []string {
	value = html.UnescapeString(value)
	value = foodNetworkBreak.ReplaceAllString(value, "\n")
	value = foodNetworkTag.ReplaceAllString(value, " ")
	var steps []string
	for _, line := range strings.Split(value, "\n") {
		line = normalize.String(foodNetworkStep.ReplaceAllString(line, ""))
		if line != "" {
			steps = append(steps, line)
		}
	}
	return steps
}
