package sites

import (
	"strings"
)

var albertHeijnScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			return albertHeijnInstructions(ctx), true, nil
		},
	},
}

func albertHeijnInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	lines := strings.Split(ctx.Schema.Instructions(), "\n")
	filtered := make([]string, 0, len(lines))
	for _, line := range lines {
		if strings.HasPrefix(strings.ToLower(line), "stap") {
			continue
		}
		filtered = append(filtered, line)
	}
	return strings.Join(filtered, "\n")
}
