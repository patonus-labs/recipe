package sites

import (
	"errors"
	"strings"
)

var aldiNordScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       aldiNordAuthor,
		"instructions": aldiNordInstructions,
		"site_name": func(ctx *Context) (any, bool, error) {
			return "ALDI", true, nil
		},
	},
}

func aldiNordAuthor(ctx *Context) (any, bool, error) {
	if ctx != nil && ctx.Schema != nil {
		if author, err := ctx.Schema.Author(); err == nil && author != "" {
			return author, true, nil
		}
	}
	return "ALDI", true, nil
}

func aldiNordInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return "", true, nil
	}
	raw := ctx.Schema.Raw()
	value, ok := raw["recipeInstructions"]
	if !ok || value == nil {
		return "", true, nil
	}
	text, ok := value.(string)
	if !ok {
		return nil, true, errors.New("aldinord: recipeInstructions is not a string")
	}
	text = strings.ReplaceAll(text, "\u00a0", " ")
	text = strings.ReplaceAll(text, "\r\n ", "\n")
	return text, true, nil
}
