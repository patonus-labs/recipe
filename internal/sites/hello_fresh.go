package sites

import (
	"regexp"

	"github.com/patonus-labs/recipe/internal/normalize"
)

var helloFreshScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"cook_time":  helloFreshCookTime,
		"prep_time":  helloFreshPrepTime,
		"total_time": helloFreshTotalTime,
	},
}

var (
	helloFreshCookPattern = regexp.MustCompile(`"totalTime":"(PT[0-9]+M)"`)
	helloFreshPrepPattern = regexp.MustCompile(`"prepTime":"(PT[0-9]+M)"`)
)

func helloFreshCookTime(ctx *Context) (any, bool, error) {
	minutes, found, err := helloFreshTime(ctx, helloFreshCookPattern)
	if err != nil {
		return nil, true, err
	}
	if !found {
		return nil, true, nil
	}
	return minutes, true, nil
}

func helloFreshPrepTime(ctx *Context) (any, bool, error) {
	minutes, found, err := helloFreshTime(ctx, helloFreshPrepPattern)
	if err != nil {
		return nil, true, err
	}
	if !found {
		return nil, true, nil
	}
	return minutes, true, nil
}

func helloFreshTime(ctx *Context, pattern *regexp.Regexp) (int, bool, error) {
	script := helloFreshScript(ctx)
	if script == "" {
		return 0, false, nil
	}
	match := pattern.FindStringSubmatch(script)
	if match == nil {
		return 0, false, nil
	}
	minutes, ok, err := normalize.Minutes(match[1])
	if err != nil {
		return 0, false, err
	}
	if !ok {
		return 0, false, nil
	}
	return minutes, true, nil
}

func helloFreshTotalTime(ctx *Context) (any, bool, error) {
	prep, prepFound, err := helloFreshTime(ctx, helloFreshPrepPattern)
	if err != nil {
		return nil, true, err
	}
	cook, cookFound, err := helloFreshTime(ctx, helloFreshCookPattern)
	if err != nil {
		return nil, true, err
	}
	if !prepFound && !cookFound {
		return nil, true, nil
	}
	total := 0
	if prepFound {
		total += prep
	}
	if cookFound {
		total += cook
	}
	return total, true, nil
}

func helloFreshScript(ctx *Context) string {
	if ctx == nil || ctx.DOM == nil {
		return ""
	}
	return ctx.DOM.Text("script#__NEXT_DATA__")
}
