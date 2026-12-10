package sites

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/patonus-labs/recipe/internal/normalize"
)

// ThirtySeconds ports recipe_scrapers.ThirtySeconds for 30seconds.com.
var thirtySecondsScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"author":       thirtySecondsAuthor,
		"image":        thirtySecondsImage,
		"ingredients":  thirtySecondsIngredients,
		"instructions": thirtySecondsInstructions,
		"site_name": func(ctx *Context) (any, bool, error) {
			if ctx == nil || ctx.OpenGraph == nil {
				return nil, false, nil
			}
			name, err := ctx.OpenGraph.SiteName()
			if err != nil {
				return nil, false, nil
			}
			return name, true, nil
		},
		"title":      thirtySecondsTitle,
		"total_time": thirtySecondsTotalTime,
		"yields":     thirtySecondsYields,
	},
}

var (
	thirtySecondsScriptRegex       = regexp.MustCompile(`(?s)<script[^>]+type=['"]application/ld\+json['"][^>]*>(.*?)</script>`)
	thirtySecondsTotalTimeRegex    = regexp.MustCompile(`(?i)Total Time:\s*([^<\n]+)`)
	thirtySecondsServingsRegex     = regexp.MustCompile(`(?i)Servings:\s*([0-9]+)`)
	thirtySecondsIngredientsRegex  = regexp.MustCompile(`(?i)<strong>\s*Ingredients\s*</strong>`)
	thirtySecondsServingsPartRegex = regexp.MustCompile(`(?is)Servings:.*?</p>`)
	thirtySecondsDirectionsRegex   = regexp.MustCompile(`(?is)(?:Here.{0,4}s how to make it|Directions|Instructions|Method|Steps)\b.*?<ol>(.*?)</ol>`)
	thirtySecondsListItemRegex     = regexp.MustCompile(`(?s)<li>(.*?)</li>`)
)

func thirtySecondsCachedHTML(ctx *Context) string {
	if ctx == nil {
		return ""
	}
	if ctx.Cache == nil {
		ctx.Cache = map[string]any{}
	}
	if cached, ok := ctx.Cache["html"].(string); ok {
		return cached
	}
	html := string(ctx.HTML)
	ctx.Cache["html"] = html
	return html
}

func thirtySecondsCachedArticle(ctx *Context) map[string]any {
	if ctx == nil {
		return nil
	}
	if ctx.Cache == nil {
		ctx.Cache = map[string]any{}
	}
	if cached, ok := ctx.Cache["article"].(map[string]any); ok {
		return cached
	}
	article := thirtySecondsArticle(thirtySecondsCachedHTML(ctx))
	ctx.Cache["article"] = article
	return article
}

// thirtySecondsArticle returns the first JSON-LD node with a name or headline.
func thirtySecondsArticle(html string) map[string]any {
	for _, match := range thirtySecondsScriptRegex.FindAllStringSubmatch(html, -1) {
		if len(match) < 2 {
			continue
		}
		var decoded any
		if err := json.Unmarshal([]byte(match[1]), &decoded); err != nil {
			continue
		}
		candidates := []any{decoded}
		if list, ok := decoded.([]any); ok {
			candidates = list
		}
		for _, candidate := range candidates {
			object, ok := candidate.(map[string]any)
			if !ok {
				continue
			}
			if thirtySecondsTruthy(object["name"]) || thirtySecondsTruthy(object["headline"]) {
				return object
			}
		}
	}
	return nil
}

func thirtySecondsTruthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case bool:
		return v
	case float64:
		return v != 0
	case []any:
		return len(v) > 0
	case map[string]any:
		return len(v) > 0
	default:
		return true
	}
}

func thirtySecondsAuthor(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	article := thirtySecondsCachedArticle(ctx)
	author := article["author"]
	if list, ok := author.([]any); ok {
		if len(list) == 0 {
			author = nil
		} else {
			author = list[0]
		}
	}
	if object, ok := author.(map[string]any); ok {
		author = object["name"]
	}
	if author == nil {
		return nil, true, nil
	}
	return fmt.Sprint(author), true, nil
}

func thirtySecondsTitle(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return "", true, nil
	}
	article := thirtySecondsCachedArticle(ctx)
	var value any = ""
	if thirtySecondsTruthy(article["name"]) {
		value = article["name"]
	} else if thirtySecondsTruthy(article["headline"]) {
		value = article["headline"]
	}
	return normalize.String(fmt.Sprint(value)), true, nil
}

func thirtySecondsImage(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	article := thirtySecondsCachedArticle(ctx)
	var image any
	if article != nil {
		image = article["image"]
	}
	if list, ok := image.([]any); ok {
		if len(list) == 0 {
			image = nil
		} else {
			image = list[0]
		}
	}
	if object, ok := image.(map[string]any); ok {
		image = object["url"]
	}
	if thirtySecondsTruthy(image) {
		return fmt.Sprint(image), true, nil
	}
	if ctx.OpenGraph == nil {
		return nil, false, nil
	}
	fallback, err := ctx.OpenGraph.Image()
	if err != nil {
		return nil, false, nil //nolint:nilerr // fall back to no image
	}
	return fallback, true, nil
}

func thirtySecondsTotalTime(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	match := thirtySecondsTotalTimeRegex.FindStringSubmatch(thirtySecondsCachedHTML(ctx))
	if match == nil {
		return 0, true, nil
	}
	minutes, ok, err := normalize.Minutes(match[1])
	if err != nil || !ok {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return minutes, true, nil
}

func thirtySecondsYields(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return nil, false, nil
	}
	match := thirtySecondsServingsRegex.FindStringSubmatch(thirtySecondsCachedHTML(ctx))
	if match == nil {
		return nil, true, nil
	}
	value, err := normalize.Yields(match[1] + " servings")
	if err != nil {
		return nil, true, nil //nolint:nilerr // unavailable when parsing fails
	}
	return value, true, nil
}

func thirtySecondsIngredients(ctx *Context) (any, bool, error) {
	out := []string{}
	if ctx == nil {
		return out, true, nil
	}
	html := thirtySecondsCachedHTML(ctx)
	start := thirtySecondsIngredientsRegex.FindStringIndex(html)
	startEnd := 0
	if start != nil {
		startEnd = start[1]
	} else {
		fallback := thirtySecondsServingsPartRegex.FindStringIndex(html)
		if fallback == nil {
			return out, true, nil
		}
		startEnd = fallback[1]
	}
	directions := thirtySecondsDirectionsRegex.FindStringIndex(html)
	end := len(html)
	if directions != nil {
		end = directions[0]
	}
	if ordered := strings.Index(html[startEnd:], "<ol"); ordered != -1 {
		if absolute := startEnd + ordered; absolute < end {
			end = absolute
		}
	}
	if end < startEnd {
		return out, true, nil
	}
	for _, match := range thirtySecondsListItemRegex.FindAllStringSubmatch(html[startEnd:end], -1) {
		if len(match) < 2 {
			continue
		}
		if text := normalize.String(match[1]); text != "" {
			out = append(out, text)
		}
	}
	return out, true, nil
}

func thirtySecondsInstructions(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return "", true, nil
	}
	match := thirtySecondsDirectionsRegex.FindStringSubmatch(thirtySecondsCachedHTML(ctx))
	if len(match) < 2 {
		return "", true, nil
	}
	parts := []string{}
	for _, item := range thirtySecondsListItemRegex.FindAllStringSubmatch(match[1], -1) {
		if len(item) < 2 {
			continue
		}
		if text := normalize.String(item[1]); text != "" {
			parts = append(parts, text)
		}
	}
	return strings.Join(parts, "\n"), true, nil
}
