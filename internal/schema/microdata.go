package schema

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
	"github.com/patonus-labs/recipe/internal/dom"
)

// extractMicrodata extracts a schema.org Recipe item from HTML microdata. It
// returns an empty Data when the document does not contain a Recipe item.
func extractMicrodata(htmlBytes []byte) (*Data, error) {
	doc, err := dom.Parse(htmlBytes)
	if err != nil {
		return nil, err
	}
	return extractMicrodataDocument(doc)
}

func extractMicrodataDocument(doc *dom.Document) (*Data, error) {
	empty := &Data{people: map[string]map[string]any{}, ratings: map[string]map[string]any{}}
	scopes := doc.Selections("[itemscope]")
	if scopes == nil {
		return empty, nil
	}
	hasRecipe := false
	scopes.Each(func(_ int, scope *goquery.Selection) {
		if microdataHasType(scope, "Recipe") {
			hasRecipe = true
		}
	})
	if !hasRecipe {
		return empty, nil
	}

	out := &Data{people: map[string]map[string]any{}, ratings: map[string]map[string]any{}}
	var recipe map[string]any
	scopes.Each(func(_ int, scope *goquery.Selection) {
		item := microdataItem(scope)
		out.collectReferences(item)
		if recipe == nil && microdataHasType(scope, "Recipe") {
			recipe = item
		}
	})
	if recipe == nil {
		return empty, nil
	}
	out.recipe = recipe
	out.format = "microdata"
	return out, nil
}

// microdataItem builds one microdata item from an element with itemscope.
// Only properties whose nearest itemscope ancestor is the element itself are
// included, which is what distinguishes an item from its nested items.
func microdataItem(scope *goquery.Selection) map[string]any {
	item := map[string]any{}
	types := microdataItemTypes(scope)
	if len(types) == 1 {
		item["@type"] = types[0]
	} else if len(types) > 1 {
		values := make([]any, 0, len(types))
		for _, typ := range types {
			values = append(values, typ)
		}
		item["@type"] = values
	}
	if id, ok := scope.Attr("itemid"); ok {
		if id = strings.TrimSpace(id); id != "" {
			item["@id"] = id
		}
	}

	properties := map[string][]any{}
	microdataCollectProperties(scope, properties)
	for name, values := range properties {
		if len(values) == 0 {
			continue
		}
		if len(values) == 1 {
			item[name] = values[0]
			continue
		}
		item[name] = values
	}
	return item
}

func microdataCollectProperties(parent *goquery.Selection, properties map[string][]any) {
	parent.Children().Each(func(_ int, child *goquery.Selection) {
		names := microdataItemprops(child)
		if _, isItem := child.Attr("itemscope"); isItem {
			if len(names) > 0 {
				value := microdataItem(child)
				for _, name := range names {
					properties[name] = append(properties[name], value)
				}
			}
			return
		}
		if len(names) > 0 {
			value := microdataPropertyValue(child)
			for _, name := range names {
				properties[name] = append(properties[name], value)
			}
		}
		microdataCollectProperties(child, properties)
	})
}

// microdataPropertyValue implements the microdata value rules for an element
// that is not itself an item: content, href, src, data, value, and datetime
// attributes take precedence over the element's text content.
func microdataPropertyValue(element *goquery.Selection) string {
	switch goquery.NodeName(element) {
	case "meta":
		if content, ok := element.Attr("content"); ok {
			return strings.TrimSpace(content)
		}
	case "audio", "embed", "iframe", "img", "source", "track", "video":
		if src, ok := element.Attr("src"); ok {
			return strings.TrimSpace(src)
		}
	case "a", "area", "link":
		if href, ok := element.Attr("href"); ok {
			return strings.TrimSpace(href)
		}
	case "object":
		if data, ok := element.Attr("data"); ok {
			return strings.TrimSpace(data)
		}
	case "data", "meter":
		if value, ok := element.Attr("value"); ok {
			return strings.TrimSpace(value)
		}
	case "time":
		if datetime, ok := element.Attr("datetime"); ok && strings.TrimSpace(datetime) != "" {
			return strings.TrimSpace(datetime)
		}
	}
	if content, ok := element.Attr("content"); ok && strings.TrimSpace(content) != "" {
		return strings.TrimSpace(content)
	}
	if datetime, ok := element.Attr("datetime"); ok && strings.TrimSpace(datetime) != "" {
		return strings.TrimSpace(datetime)
	}
	return microdataTextContent(element)
}

// microdataTextContent mirrors the html_text extractor used by extruct: block
// elements produce line breaks, inline elements are separated with a space, and
// punctuation guesses suppress spaces before commas and closing brackets.
func microdataTextContent(element *goquery.Selection) string {
	const (
		stateDoubleNewline = iota
		stateNewline
		stateText
	)
	var chunks []string
	state := stateDoubleNewline
	previous := ""

	addNewlines := func(tag string) {
		switch {
		case microdataDoubleNewlineElement(tag):
			if state == stateDoubleNewline {
				return
			}
			if state == stateNewline {
				chunks = append(chunks, "\n")
			} else {
				chunks = append(chunks, "\n\n")
			}
			state = stateDoubleNewline
		case microdataNewlineElement(tag):
			if state == stateDoubleNewline || state == stateNewline {
				return
			}
			chunks = append(chunks, "\n")
			state = stateNewline
		}
	}
	addText := func(text string) {
		raw := text
		text = microdataNormalizeWhitespace(text)
		if text == "" {
			return
		}
		space := ""
		if state == stateText {
			last, _ := utf8.DecodeLastRuneInString(previous)
			trailingSpace := unicode.IsSpace(last)
			punctuation := microdataStartsWithPunctuation(text)
			if trailingSpace || (!punctuation && !strings.HasSuffix(previous, "(")) {
				space = " "
			}
		}
		chunks = append(chunks, space, text)
		state = stateText
		previous = raw
	}
	var walk func(*goquery.Selection)
	walk = func(current *goquery.Selection) {
		tag := goquery.NodeName(current)
		addNewlines(tag)
		current.Contents().Each(func(_ int, child *goquery.Selection) {
			switch name := goquery.NodeName(child); name {
			case "#text":
				addText(child.Text())
			case "#comment", "script", "style":
				return
			default:
				walk(child)
			}
		})
		addNewlines(tag)
	}
	walk(element)
	return strings.TrimSpace(strings.Join(chunks, ""))
}

func microdataNormalizeWhitespace(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func microdataStartsWithPunctuation(value string) bool {
	if value == "" {
		return false
	}
	switch value[0] {
	case ',', ':', ';', '.', '!', '?', '"', ')':
		return true
	default:
		return false
	}
}

func microdataNewlineElement(name string) bool {
	switch name {
	case "article", "aside", "br", "dd", "details", "div", "dt", "fieldset",
		"figcaption", "footer", "form", "header", "hr", "legend", "li", "main",
		"nav", "table", "tr":
		return true
	default:
		return false
	}
}

func microdataDoubleNewlineElement(name string) bool {
	switch name {
	case "blockquote", "dl", "figure", "h1", "h2", "h3", "h4", "h5", "h6",
		"ol", "p", "pre", "title", "ul":
		return true
	default:
		return false
	}
}

func microdataItemprops(element *goquery.Selection) []string {
	raw, ok := element.Attr("itemprop")
	if !ok {
		return nil
	}
	names := make([]string, 0, 1)
	for token := range strings.FieldsSeq(raw) {
		if name := microdataPropertyName(token); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func microdataItemTypes(element *goquery.Selection) []string {
	raw, ok := element.Attr("itemtype")
	if !ok {
		return nil
	}
	var types []string
	seen := map[string]bool{}
	for token := range strings.FieldsSeq(raw) {
		name, ok := microdataTypeName(token)
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		types = append(types, name)
	}
	return types
}

func microdataHasType(element *goquery.Selection, want string) bool {
	for _, typ := range microdataItemTypes(element) {
		if strings.EqualFold(typ, want) {
			return true
		}
	}
	return false
}

// microdataTypeName returns the local schema.org type name for an itemtype
// token. http/https schema.org URLs, schema: prefixes, and bare type names are
// accepted; items from other vocabularies are ignored.
func microdataTypeName(raw string) (string, bool) {
	token := strings.TrimSpace(raw)
	if token == "" || !utf8.ValidString(token) {
		return "", false
	}
	lower := strings.ToLower(token)
	if strings.HasPrefix(lower, "schema:") {
		name := strings.TrimSpace(lower[len("schema:"):])
		return microdataCanonicalType(name), name != ""
	}
	if !strings.ContainsAny(token, "/:#") {
		return microdataCanonicalType(token), true
	}
	index := indexASCIIFold(token, "schema.org")
	if index < 0 {
		return "", false
	}
	switch lower[:index] {
	case "http://", "https://", "http://www.", "https://www.":
	default:
		return "", false
	}
	name := token[index+len("schema.org"):]
	name = strings.TrimLeft(name, "/#")
	if cut := strings.IndexAny(name, "/#?"); cut >= 0 {
		name = name[:cut]
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", false
	}
	return microdataCanonicalType(name), true
}

// microdataPropertyName returns the JSON-LD-style property name for an itemprop
// token, removing absolute schema.org URLs and schema: prefixes.
func microdataPropertyName(raw string) string {
	token := strings.TrimSpace(raw)
	if token == "" || !utf8.ValidString(token) {
		return ""
	}
	lower := strings.ToLower(token)
	if strings.HasPrefix(lower, "schema:") {
		token = token[len("schema:"):]
	} else {
		if index := indexASCIIFold(token, "schema.org"); index >= 0 {
			token = token[index+len("schema.org"):]
		}
		token = strings.TrimLeft(token, "/#:")
		if cut := strings.LastIndexAny(token, "/#"); cut >= 0 {
			token = token[cut+1:]
		}
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return ""
	}
	return microdataCanonicalProperty(token)
}

func indexASCIIFold(value, sub string) int {
	for i := 0; i+len(sub) <= len(value); i++ {
		if strings.EqualFold(value[i:i+len(sub)], sub) {
			return i
		}
	}
	return -1
}

func microdataCanonicalType(name string) string {
	if canonical, ok := microdataTypeAliases[strings.ToLower(name)]; ok {
		return canonical
	}
	return name
}

func microdataCanonicalProperty(name string) string {
	if canonical, ok := microdataPropertyAliases[strings.ToLower(name)]; ok {
		return canonical
	}
	return name
}

var microdataTypeAliases = map[string]string{
	"aggregaterating":      "AggregateRating",
	"article":              "Article",
	"blogposting":          "BlogPosting",
	"breadcrumblist":       "BreadcrumbList",
	"howtosection":         "HowToSection",
	"howtostep":            "HowToStep",
	"howtotip":             "HowToTip",
	"imageobject":          "ImageObject",
	"itemlist":             "ItemList",
	"listitem":             "ListItem",
	"nutritioninformation": "NutritionInformation",
	"organization":         "Organization",
	"person":               "Person",
	"propertyvalue":        "PropertyValue",
	"rating":               "Rating",
	"recipe":               "Recipe",
	"review":               "Review",
	"webpage":              "WebPage",
	"website":              "WebSite",
}

var microdataPropertyAliases = map[string]string{
	"aggregaterating":     "aggregateRating",
	"author":              "author",
	"bestrating":          "bestRating",
	"calories":            "calories",
	"carbohydratecontent": "carbohydrateContent",
	"cholesterolcontent":  "cholesterolContent",
	"cookingmethod":       "cookingMethod",
	"cooktime":            "cookTime",
	"creator":             "creator",
	"datecreated":         "dateCreated",
	"datemodified":        "dateModified",
	"datepublished":       "datePublished",
	"description":         "description",
	"fatcontent":          "fatContent",
	"fibercontent":        "fiberContent",
	"image":               "image",
	"inlanguage":          "inLanguage",
	"ingredients":         "ingredients",
	"instructions":        "instructions",
	"item":                "item",
	"itemlistelement":     "itemListElement",
	"itemreviewed":        "itemReviewed",
	"keywords":            "keywords",
	"mainentityofpage":    "mainEntityOfPage",
	"name":                "name",
	"nutrition":           "nutrition",
	"performtime":         "performTime",
	"position":            "position",
	"preptime":            "prepTime",
	"proteincontent":      "proteinContent",
	"publisher":           "publisher",
	"ratingcount":         "ratingCount",
	"ratingvalue":         "ratingValue",
	"recipecategory":      "recipeCategory",
	"recipecuisine":       "recipeCuisine",
	"recipeingredient":    "recipeIngredient",
	"recipeinstructions":  "recipeInstructions",
	"recipetype":          "recipeType",
	"recipeyield":         "recipeYield",
	"review":              "review",
	"reviewbody":          "reviewBody",
	"reviewcount":         "reviewCount",
	"reviewrating":        "reviewRating",
	"reviews":             "reviews",
	"saturatedfatcontent": "saturatedFatContent",
	"servingsize":         "servingSize",
	"sodiumcontent":       "sodiumContent",
	"sugarcontent":        "sugarContent",
	"suitablefordiet":     "suitableForDiet",
	"text":                "text",
	"thumbnailurl":        "thumbnailUrl",
	"totaltime":           "totalTime",
	"transfatcontent":     "transFatContent",
	"unitcode":            "unitCode",
	"unittext":            "unitText",
	"url":                 "url",
	"value":               "value",
	"worstrating":         "worstRating",
	"yield":               "yield",
}
