package sites

import (
	"fmt"
	"strings"
)

var homeChefScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			raw, ok := ctx.Schema.Raw()["recipeInstructions"].(map[string]any)
			if !ok {
				return nil, true, fmt.Errorf("homechef: recipeInstructions is not an object")
			}
			elements, ok := raw["itemListElement"].([]any)
			if !ok {
				return nil, true, fmt.Errorf("homechef: itemListElement is not a list")
			}
			instructions := make([]string, 0, len(elements))
			for _, element := range elements {
				item, ok := element.(map[string]any)
				if !ok {
					continue
				}
				name, nameOK := item["name"].(string)
				description, descriptionOK := item["description"].(string)
				if !nameOK || !descriptionOK {
					return nil, true, fmt.Errorf("homechef: instruction is missing name or description")
				}
				instructions = append(instructions, name+"\n\n"+description)
			}
			return strings.Join(instructions, "\n"), true, nil
		},
	},
}
