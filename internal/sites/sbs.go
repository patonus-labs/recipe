package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"

	"github.com/patonus-labs/recipe/internal/instruction"
	"github.com/patonus-labs/recipe/internal/normalize"
	"github.com/patonus-labs/recipe/internal/schema"
)

// Sbs registers sbs.com.au as a supported site. The Recipe schema stores the
// whole method as one concatenated string (with recommendation links appended
// in some posts), while the page renders each step as a paragraph in a
// dedicated instructions section; the override reads those paragraphs.
var sbsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": sbsInstructions,
	},
}

func sbsInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	sections := ctx.DOM.Selections("section[data-testid='recipe-instructions-section']")
	if sections == nil || sections.Length() == 0 {
		return nil, false, nil
	}
	var steps []schema.Instruction
	stopped := false
	sections.Each(func(_ int, section *goquery.Selection) {
		if stopped {
			return
		}
		heading := normalize.String(section.Find("h2").First().Text())
		if !strings.EqualFold(heading, "Instructions") {
			return
		}
		section.Find("p.bodyParagaph").Each(func(_ int, paragraph *goquery.Selection) {
			if stopped {
				return
			}
			if len(steps) > 0 && paragraph.Find("a").Length() > 0 {
				stopped = true
				return
			}
			text := normalize.String(paragraph.Text())
			if text == "" {
				return
			}
			if strings.HasPrefix(strings.ToLower(text), "want more recipes like this") {
				stopped = true
				return
			}
			steps = append(steps, schema.Instruction{
				Text: text,
				Kind: string(instruction.Classify(text)),
			})
		})
	})
	steps = filterNoiseSteps(steps)
	if len(steps) == 0 {
		return nil, false, nil
	}
	return steps, true, nil
}
