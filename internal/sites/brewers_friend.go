package sites

import "errors"

var brewersFriendScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"description": func(ctx *Context) (any, bool, error) {
			return nil, true, errors.New("FieldNotProvidedByWebsiteException: description is not provided by this site")
		},
	},
}
