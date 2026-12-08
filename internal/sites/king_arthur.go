package sites

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/normalize"
)

var kingArthurScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"instructions": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.Schema == nil {
				return nil, false, nil
			}
			instructions := ctx.Schema.Instructions()
			doc, err := dom.Parse([]byte(instructions))
			if err == nil {
				paragraphs := doc.Selections("p")
				if paragraphs != nil && paragraphs.Length() > 0 {
					parts := make([]string, 0, paragraphs.Length())
					paragraphs.Each(func(_ int, paragraph *goquery.Selection) {
						parts = append(parts, normalize.String(paragraph.Text()))
					})
					return strings.Join(parts, "\n"), true, nil
				}
			}
			return instructions, true, nil
		},
	},
}
