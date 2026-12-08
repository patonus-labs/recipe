package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// ThePlantBasedSchool ports recipe_scrapers.ThePlantBasedSchool for
// theplantbasedschool.com.
var thePlantBasedSchoolScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"equipment": Equipment,
		"instructions": func(ctx *Context) (any, bool, error) {
			return thePlantBasedSchoolInstructions(ctx), true, nil
		},
	},
}

// thePlantBasedSchoolInstructions uses only the direct span children of each
// WPRM instruction text, joining their raw text with newlines.
func thePlantBasedSchoolInstructions(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	lines := []string{}
	ctx.DOM.Selections(".wprm-recipe-instruction-text").Each(func(_ int, instruction *goquery.Selection) {
		instruction.ChildrenFiltered("span").Each(func(_ int, span *goquery.Selection) {
			lines = append(lines, span.Text())
		})
	})
	return strings.Join(lines, "\n")
}
