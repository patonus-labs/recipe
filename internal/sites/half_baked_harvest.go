package sites

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	halfBakedHarvestInlineStepPattern        = regexp.MustCompile(`([.!?])\s*(\d+\.\s)`)
	halfBakedHarvestLeadingStepNumberPattern = regexp.MustCompile(`^\d+\.\s*`)
)

func halfBakedHarvestSteps(text string) []string {
	text = strings.TrimSpace(text)
	matches := halfBakedHarvestInlineStepPattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return nil
	}
	steps := make([]string, 0, len(matches)+1)
	position := 0
	for _, match := range matches {
		step := strings.TrimSpace(text[position:match[3]])
		if step != "" {
			steps = append(steps, halfBakedHarvestLeadingStepNumberPattern.ReplaceAllString(step, ""))
		}
		position = match[4]
	}
	if step := strings.TrimSpace(text[position:]); step != "" {
		steps = append(steps, halfBakedHarvestLeadingStepNumberPattern.ReplaceAllString(step, ""))
	}
	return steps
}

var halfBakedHarvestScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			raw := ctx.Schema.Raw()["recipeInstructions"]
			if instructions, ok := raw.([]any); ok && len(instructions) == 1 {
				if step, ok := instructions[0].(map[string]any); ok && fmt.Sprint(step["@type"]) == "HowToStep" {
					if text, ok := step["text"].(string); ok {
						steps := halfBakedHarvestSteps(text)
						if len(steps) > 1 {
							return strings.Join(steps, "\n"), true, nil
						}
					}
				}
			}
			return ctx.Schema.Instructions(), true, nil
		},
	},
}
