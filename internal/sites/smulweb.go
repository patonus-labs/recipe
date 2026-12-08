package sites

import "regexp"

var smulwebInstructionDelimiter = regexp.MustCompile(`(\.|\))\s*([A-Z])`)

var smulwebScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			instructions := ctx.Schema.Instructions()
			return smulwebInstructionDelimiter.ReplaceAllString(instructions, "$1\n$2"), true, nil
		},
	},
}
