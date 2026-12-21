package sites

import "strings"

// TastingTable ports recipe_scrapers.TastingTable for tastingtable.com. The
// page publishes schema.org Recipe JSON-LD; the only override splits a
// comma-joined schema category such as "dinner, side dish".
var tastingTableScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": tastingTableCategory,
	},
}

func tastingTableCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.Schema == nil {
		return nil, false, nil
	}
	raw, err := ctx.Schema.Category()
	if err != nil {
		return nil, false, nil //nolint:nilerr // schema category unavailable; leave fallback unchanged
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}
