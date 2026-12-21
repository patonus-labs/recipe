package sites

// HairyBikers ports rcpr's hairybikers.com extractor. The page publishes
// schema.org microdata, but the recipeCategory values are anchors whose href is
// picked up by generic microdata extraction instead of the visible tag text.
var hairyBikersScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"category": hairyBikersCategory,
	},
}

func hairyBikersCategory(ctx *Context) (any, bool, error) {
	if ctx == nil || ctx.DOM == nil {
		return nil, false, nil
	}
	out := []string{}
	for _, value := range Texts(ctx, `[itemprop="recipeCategory"]`) {
		if value != "" {
			out = append(out, value)
		}
	}
	if len(out) == 0 {
		return nil, false, nil
	}
	return out, true, nil
}
