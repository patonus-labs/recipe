// Package schema extracts schema.org Recipe data from JSON-LD and microdata.
package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"github.com/patonus-labs/recipe/internal/dom"
	"github.com/patonus-labs/recipe/internal/instruction"
)

// ErrNotAvailable means the schema layer does not provide the requested field.
var ErrNotAvailable = errors.New("schema: field not available")

// Mode selects a site-specific SchemaOrg subclass behavior.
type Mode string

const (
	DefaultMode         Mode = ""
	ChefkochMode        Mode = "chefkoch"
	MadameMode          Mode = "madame"
	EinfachKochenMode   Mode = "einfachkochen"
	ZeitWochenmarktMode Mode = "zeitwochenmarkt"
	PaulaDeenMode       Mode = "pauladeen"
)

// Data is the extracted schema.org recipe data and the reference maps needed
// by the upstream schema plugin.
type Data struct {
	recipe      map[string]any
	websiteName string
	people      map[string]map[string]any
	ratings     map[string]map[string]any
	format      string
	mode        Mode
}

// Parse extracts JSON-LD schema.org data. Microdata extraction is a follow-up
// in the same package.
func Parse(htmlBytes []byte) (*Data, error) {
	return ParseMode(htmlBytes, DefaultMode)
}

// ParseMode extracts schema.org data using a site-specific SchemaOrg mode.
func ParseMode(htmlBytes []byte, mode Mode) (*Data, error) {
	if mode == PaulaDeenMode {
		htmlBytes = paulaDeenTrailingSemicolon.ReplaceAll(htmlBytes, []byte("}</script>"))
	}
	doc, err := dom.Parse(htmlBytes)
	if err != nil {
		return nil, err
	}
	return parseModeWithDocument(doc, mode)
}

// ParseModeDocument extracts schema.org data using an already parsed DOM.
// Plain modes can reuse doc; PaulaDeenMode re-parses because it rewrites the
// script payload before HTML parsing.
func ParseModeDocument(htmlBytes []byte, doc *dom.Document, mode Mode) (*Data, error) {
	if mode == PaulaDeenMode {
		htmlBytes = paulaDeenTrailingSemicolon.ReplaceAll(htmlBytes, []byte("}</script>"))
		repaired, err := dom.Parse(htmlBytes)
		if err != nil {
			return nil, err
		}
		doc = repaired
	}
	return parseModeWithDocument(doc, mode)
}

func parseModeWithDocument(doc *dom.Document, mode Mode) (*Data, error) {
	items := make([]any, 0)
	doc.WalkTags("script", func(script *html.Node) {
		typ := dom.NodeAttr(script, "type")
		if !strings.EqualFold(strings.TrimSpace(typ), "application/ld+json") {
			return
		}
		text := dom.NodeText(script)
		if !schemaScriptRelevant(text) {
			return
		}
		var item any
		if err := json.Unmarshal([]byte(sanitizeJSON(text)), &item); err != nil {
			return
		}
		items = append(items, item)
	})
	out := &Data{people: map[string]map[string]any{}, ratings: map[string]map[string]any{}, mode: mode}
	for _, item := range items {
		out.collectReferences(item)
	}
	itemListRecipeFound := false
	if mode == ZeitWochenmarktMode {
		if recipe := itemListRecipe(items); recipe != nil {
			out.recipe = recipe
			out.format = "json-ld"
			itemListRecipeFound = true
		}
	}
	for _, item := range items {
		if itemListRecipeFound {
			break
		}
		for _, node := range flattenEntity(item) {
			recipe := out.findRecipe(node)
			if recipe == nil {
				continue
			}
			if out.recipe == nil {
				out.recipe = recipe
				out.format = "json-ld"
				continue
			}
			if sameRecipe(out.recipe, recipe) {
				for key, value := range recipe {
					if _, exists := out.recipe[key]; !exists {
						out.recipe[key] = value
					}
				}
			}
		}
	}
	if out.recipe == nil {
		if micro, err := extractMicrodataDocument(doc); err == nil && micro.Available() {
			out.recipe = micro.recipe
			if micro.websiteName != "" {
				out.websiteName = micro.websiteName
			}
			for key, value := range micro.people {
				out.people[key] = value
			}
			for key, value := range micro.ratings {
				out.ratings[key] = value
			}
			out.format = "microdata"
		}
	}
	return out, nil
}

// Available reports whether a Recipe entity was found.
func (d *Data) Available() bool { return d != nil && d.recipe != nil }

// Format returns "json-ld", "microdata", or "".
func (d *Data) Format() string {
	if d == nil {
		return ""
	}
	return d.format
}

// Raw returns the underlying Recipe map.
func (d *Data) Raw() map[string]any {
	if d == nil {
		return nil
	}
	return d.recipe
}

func (d *Data) collectReferences(item any) {
	for _, node := range flattenEntity(item) {
		if site := findType(node, "WebSite"); site != nil {
			if name, ok := site["name"].(string); ok {
				d.websiteName = name
			}
		}
		if person := findType(node, "Person"); person != nil {
			key := stringValue(person["@id"])
			if key == "" {
				key = stringValue(person["url"])
			}
			if key != "" {
				d.people[key] = person
			}
		}
		if rating := findType(node, "AggregateRating"); rating != nil {
			if id := stringValue(rating["@id"]); id != "" {
				d.ratings[id] = rating
			}
		}
	}
}

func sameRecipe(first, second map[string]any) bool {
	for _, key := range []string{"@id", "name"} {
		a := stringValue(first[key])
		b := stringValue(second[key])
		if a != "" && a == b {
			return true
		}
	}
	return false
}

func (d *Data) findRecipe(item any) map[string]any {
	for _, node := range flattenEntity(item) {
		if containsType(node, "Recipe") {
			return node
		}
		if containsType(node, "WebPage") {
			if main, ok := node["mainEntity"].(map[string]any); ok && containsType(main, "Recipe") {
				return main
			}
		}
	}
	return nil
}

func flattenEntity(item any) []map[string]any {
	switch value := item.(type) {
	case []any:
		out := make([]map[string]any, 0, len(value))
		for _, entry := range value {
			out = append(out, flattenEntity(entry)...)
		}
		return out
	case map[string]any:
		out := []map[string]any{value}
		if graph, ok := value["@graph"]; ok {
			switch nodes := graph.(type) {
			case map[string]any:
				if _, isEntity := nodes["@type"]; isEntity {
					out = append(out, nodes)
				} else {
					for _, node := range nodes {
						out = append(out, flattenEntity(node)...)
					}
				}
			default:
				out = append(out, flattenEntity(graph)...)
			}
		}
		return out
	default:
		return nil
	}
}

// itemListRecipe returns the first Recipe embedded in an ItemList entry. Some
// sites (Zeit Wochenmarkt) publish the recipe only as itemListElement[0].item.
func itemListRecipe(items []any) map[string]any {
	for _, item := range items {
		for _, node := range flattenEntity(item) {
			if !containsType(node, "ItemList") {
				continue
			}
			list, _ := node["itemListElement"].([]any)
			if len(list) == 0 {
				continue
			}
			entry, _ := list[0].(map[string]any)
			recipe, _ := entry["item"].(map[string]any)
			if containsType(recipe, "Recipe") {
				return recipe
			}
		}
	}
	return nil
}

func findType(item any, typ string) map[string]any {
	for _, node := range flattenEntity(item) {
		if containsType(node, typ) {
			return node
		}
	}
	return nil
}

func containsType(item map[string]any, typ string) bool {
	raw, ok := item["@type"]
	if !ok {
		return false
	}
	switch value := raw.(type) {
	case string:
		return strings.Contains(strings.ToLower(value), strings.ToLower(typ))
	case []any:
		for _, entry := range value {
			if strings.Contains(strings.ToLower(fmt.Sprint(entry)), strings.ToLower(typ)) {
				return true
			}
		}
	}
	return false
}

// SiteName returns the WebSite name from schema.
func (d *Data) SiteName() (string, error) {
	if d == nil || d.websiteName == "" {
		return "", ErrNotAvailable
	}
	return normalizeString(d.websiteName), nil
}

// Language returns inLanguage or language.
func (d *Data) Language() (string, error) {
	value, ok := d.first("inLanguage", "language")
	if !ok {
		return "", ErrNotAvailable
	}
	return fmt.Sprint(value), nil
}

// Title returns the Recipe name.
func (d *Data) Title() (string, error) {
	value, ok := d.field("name")
	if !ok {
		return "", ErrNotAvailable
	}
	return normalizeString(fmt.Sprint(value)), nil
}

// Category returns recipeCategory, joining lists with commas.
func (d *Data) Category() (string, error) {
	value, ok := d.field("recipeCategory")
	if !ok || value == nil {
		return "", ErrNotAvailable
	}
	switch value.(type) {
	case string, []any:
	default:
		return "", ErrNotAvailable
	}
	text := normalizeString(joinValue(value, ","))
	if text == "" {
		return "", ErrNotAvailable
	}
	return text, nil
}

// Categories returns recipeCategory as a normalized list. A single string is
// returned as one element; it is not split on commas.
func (d *Data) Categories() []string {
	value, ok := d.field("recipeCategory")
	if !ok || value == nil {
		return nil
	}
	list, isList := value.([]any)
	if !isList {
		list = []any{value}
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		text := normalizeString(fmt.Sprint(item))
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

// Author returns the recipe author, following Person references.
func (d *Data) Author() (string, error) {
	value, ok := d.first("author", "Author")
	if !ok {
		return "", ErrNotAvailable
	}
	if list, isList := value.([]any); isList && len(list) > 0 {
		value = list[0]
	}
	if object, isObject := value.(map[string]any); isObject {
		key := stringValue(object["@id"])
		if key == "" {
			key = stringValue(object["url"])
		}
		if person, found := d.people[key]; found {
			object = person
		}
		if name, hasName := object["name"]; hasName {
			value = name
		}
	}
	if text, isString := value.(string); isString && text != "" {
		if normalized := normalizeString(text); normalized != "" {
			return normalized, nil
		}
	}
	return "", ErrNotAvailable
}

// TotalTime returns total time in minutes, falling back to prep + cook.
func (d *Data) TotalTime() (int, error) {
	_, hasTotal := d.field("totalTime")
	_, hasPrep := d.field("prepTime")
	_, hasCook := d.field("cookTime")
	if !hasTotal && !hasPrep && !hasCook {
		return 0, ErrNotAvailable
	}
	if total, ok := d.duration("totalTime"); ok && total != 0 {
		return total, nil
	}
	prep, _ := d.duration("prepTime")
	cook, _ := d.duration("cookTime")
	if prep != 0 || cook != 0 {
		return prep + cook, nil
	}
	return 0, ErrNotAvailable
}

// CookTime returns cooking time in minutes.
func (d *Data) CookTime() (int, error) {
	if _, ok := d.field("cookTime"); !ok {
		return 0, ErrNotAvailable
	}
	if value, ok := d.duration("cookTime"); ok {
		return value, nil
	}
	return 0, ErrNotAvailable
}

// PrepTime returns preparation time in minutes.
func (d *Data) PrepTime() (int, error) {
	if _, ok := d.field("prepTime"); !ok {
		return 0, ErrNotAvailable
	}
	if value, ok := d.duration("prepTime"); ok {
		return value, nil
	}
	return 0, ErrNotAvailable
}

// Yields returns the recipe yield.
func (d *Data) Yields() (string, error) {
	value, ok := d.first("recipeYield", "yield")
	if !ok || value == nil {
		return "", ErrNotAvailable
	}
	return getYields(value)
}

// Image returns the first image URL. Relative images are returned as "" to
// match upstream.
func (d *Data) Image() (string, error) {
	value, ok := d.field("image")
	if !ok || value == nil {
		return "", ErrNotAvailable
	}
	if list, isList := value.([]any); isList {
		if len(list) == 0 {
			return "", ErrNotAvailable
		}
		value = list[0]
	}
	if object, isObject := value.(map[string]any); isObject {
		value = object["url"]
	}
	image := fmt.Sprint(value)
	if !strings.Contains(image, "http://") && !strings.Contains(image, "https://") {
		return "", nil
	}
	return image, nil
}

// Ingredients returns normalized recipe ingredients.
func (d *Data) Ingredients() []string {
	value, _ := d.first("recipeIngredient", "ingredients")
	items, ok := value.([]any)
	if !ok {
		if text, isString := value.(string); isString {
			items = []any{text}
		}
	}
	if len(items) > 0 {
		if nested, isList := items[0].([]any); isList {
			items = flattenAnyList(items)
			_ = nested
		}
	}
	var out []string
	for _, item := range items {
		text := ingredientString(item)
		text = normalizeString(text)
		if text != "" {
			out = append(out, text)
		}
	}
	return out
}

// Nutrients returns the nutrition map normalized like upstream.
func (d *Data) Nutrients() map[string]string {
	nutrition, ok := d.field("nutrition")
	if !ok {
		return map[string]string{}
	}
	object, ok := nutrition.(map[string]any)
	if !ok {
		return map[string]string{}
	}
	out := map[string]string{}
	for key, value := range object {
		if key == "" || emptyNutrient(value) || strings.HasPrefix(key, "@") || key == "type" {
			continue
		}
		valueText := normalizeString(fmt.Sprint(value))
		if valueText == "" {
			continue
		}
		out[normalizeString(key)] = valueText
	}
	return out
}

// Instructions returns the flattened instruction text.
func (d *Data) Instructions() string {
	value, _ := d.first("recipeInstructions", "RecipeInstructions")
	if value == nil {
		return ""
	}
	if object, ok := value.(map[string]any); ok {
		value = object["itemListElement"]
	}
	if text, ok := value.(string); ok {
		return text
	}
	if list, ok := value.([]any); ok && len(list) > 0 {
		allLists := true
		for _, item := range list {
			if _, ok := item.([]any); !ok {
				allLists = false
				break
			}
		}
		if allLists {
			value = flattenAnyList(list)
		}
	}
	var parts []string
	if list, ok := value.([]any); ok {
		for _, item := range list {
			parts = append(parts, instructionText(item, d.mode)...)
		}
	} else {
		parts = instructionText(value, d.mode)
	}
	for i, part := range parts {
		parts[i] = normalizeString(part)
	}
	return strings.Join(parts, "\n")
}

// Instruction is the structured view of one recipe step. Kind is "step" or
// "tip". Section is the enclosing HowToSection name, when present.
type Instruction struct {
	Section  string
	Name     string
	Text     string
	ImageURL string
	Kind     string
}

// NeedsStructuredInstructions reports whether the raw instruction value
// carries names, sections, tips, images, or nested steps. Simple string or
// text-only step lists are fully represented by the flat instruction list, so
// callers can skip the structured traversal for them.
func (d *Data) NeedsStructuredInstructions() bool {
	value, _ := d.first("recipeInstructions", "RecipeInstructions")
	return instructionValueNeedsStructure(value)
}

func instructionValueNeedsStructure(value any) bool {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			if instructionValueNeedsStructure(item) {
				return true
			}
		}
	case map[string]any:
		typ := fmt.Sprint(v["@type"])
		if strings.Contains(typ, "HowToSection") || strings.Contains(typ, "HowToTip") {
			return true
		}
		if instructionString(v["name"]) != "" || v["image"] != nil {
			return true
		}
		if _, ok := v["itemListElement"]; ok {
			return true
		}
	}
	return false
}

// StructuredInstructions returns recipeInstructions preserving sections, step
// names, tips, and step images. Instructions remains the flat string used by
// the upstream parity contract.
func (d *Data) StructuredInstructions() []Instruction {
	value, _ := d.first("recipeInstructions", "RecipeInstructions")
	if value == nil {
		return nil
	}
	var out []Instruction
	appendStructuredInstructions(value, "", &out)
	for i := range out {
		if out[i].Kind == "" {
			out[i].Kind = string(instruction.Classify(out[i].Text))
		}
		if out[i].Kind == "" {
			out[i].Kind = string(instruction.Step)
		}
	}
	if len(out) > 0 {
		kinds := make([]instruction.Kind, len(out))
		for i := range out {
			kinds[i] = instruction.Kind(out[i].Kind)
		}
		instruction.EnsureStep(kinds)
		for i := range out {
			out[i].Kind = string(kinds[i])
		}
	}
	return out
}

func appendStructuredInstructions(value any, section string, out *[]Instruction) {
	switch v := value.(type) {
	case string:
		for _, line := range strings.Split(v, "\n") {
			if text := normalizeString(line); text != "" {
				*out = append(*out, Instruction{Section: section, Text: text})
			}
		}
	case []any:
		for _, item := range v {
			appendStructuredInstructions(item, section, out)
		}
	case map[string]any:
		typ := fmt.Sprint(v["@type"])
		if strings.Contains(typ, "HowToSection") {
			nextSection := section
			if name := normalizeString(instructionString(v["name"])); name != "" {
				nextSection = name
			}
			if elements, ok := v["itemListElement"]; ok {
				appendStructuredInstructions(elements, nextSection, out)
				return
			}
		}
		if elements, ok := v["itemListElement"]; ok && !strings.Contains(typ, "HowToStep") && !strings.Contains(typ, "HowToTip") {
			nextSection := section
			if name := normalizeString(instructionString(v["name"])); name != "" {
				nextSection = name
			}
			appendStructuredInstructions(elements, nextSection, out)
			return
		}
		name := normalizeString(instructionString(v["name"]))
		text := normalizeString(instructionString(v["text"]))
		if text == "" {
			text = name
			name = ""
		}
		if text == "" {
			return
		}
		if name != "" && strings.HasPrefix(text, strings.TrimRight(name, ".…")) {
			name = ""
		}
		kind := string(instruction.Step)
		if strings.Contains(typ, "HowToTip") {
			kind = string(instruction.Tip)
		}
		*out = append(*out, Instruction{
			Section:  section,
			Name:     name,
			Text:     text,
			ImageURL: instructionImage(v["image"]),
			Kind:     kind,
		})
	}
}

func instructionString(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if text := instructionString(item); text != "" {
				parts = append(parts, text)
			}
		}
		return strings.Join(parts, " ")
	default:
		return fmt.Sprint(v)
	}
}

func instructionImage(value any) string {
	switch v := value.(type) {
	case string:
		return normalizeString(v)
	case map[string]any:
		for _, key := range []string{"url", "contentUrl", "@id"} {
			if image := stringValue(v[key]); image != "" {
				return normalizeString(image)
			}
		}
	case []any:
		for _, item := range v {
			if image := instructionImage(item); image != "" {
				return image
			}
		}
	}
	return ""
}

// Ratings returns the rating value, including upstream's zero-string quirk.
func (d *Data) Ratings() (float64, error) {
	value, ok := d.ratingField("ratingValue")
	if !ok || value == nil {
		return 0, ErrNotAvailable
	}
	text := strings.TrimSpace(fmt.Sprint(value))
	if text == "" {
		return 0, ErrNotAvailable
	}
	number, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, ErrNotAvailable
	}
	// A zero rating carries no information, regardless of whether the source
	// encoded it as a number or a string.
	if number <= 0 {
		return 0, ErrNotAvailable
	}
	// Some sites publish a 10- or 100-point scale. Normalize to five points
	// when bestRating is present so consumers see a consistent scale.
	if best, ok := d.ratingField("bestRating"); ok && best != nil {
		if bestValue, err := strconv.ParseFloat(strings.TrimSpace(fmt.Sprint(best)), 64); err == nil && bestValue > 5 {
			number = number / bestValue * 5
		}
	}
	if number > 5 {
		number = 5
	}
	return math.Round(number*100) / 100, nil
}

// RatingsCount returns ratingCount or reviewCount.
func (d *Data) RatingsCount() (int, error) {
	value, ok := d.ratingField("ratingCount")
	if !ok || value == nil {
		value, ok = d.ratingField("reviewCount")
	}
	if !ok || value == nil {
		return 0, ErrNotAvailable
	}
	number, err := strconv.ParseFloat(fmt.Sprint(value), 64)
	if err != nil || number == 0 {
		return 0, ErrNotAvailable
	}
	return int(number), nil
}

// Cuisine returns recipeCuisine, joining lists with commas.
func (d *Data) Cuisine() (string, error) {
	value, ok := d.field("recipeCuisine")
	if !ok || value == nil {
		return "", ErrNotAvailable
	}
	if list, isList := value.([]any); isList {
		parts := make([]string, 0, len(list))
		for _, item := range list {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, ","), nil
	}
	return fmt.Sprint(value), nil
}

// Description returns the recipe description.
func (d *Data) Description() (string, error) {
	value, ok := d.field("description")
	if !ok || value == nil {
		return "", ErrNotAvailable
	}
	if list, isList := value.([]any); isList {
		if len(list) == 0 {
			return "", ErrNotAvailable
		}
		value = list[0]
	}
	text, isString := value.(string)
	if !isString {
		return "", ErrNotAvailable
	}
	return normalizeString(text), nil
}

// CookingMethod returns cookingMethod.
func (d *Data) CookingMethod() (string, error) {
	value, ok := d.field("cookingMethod")
	if !ok || value == nil {
		return "", ErrNotAvailable
	}
	if list, isList := value.([]any); isList {
		if len(list) == 0 {
			return "", ErrNotAvailable
		}
		value = list[0]
	}
	if _, isString := value.(string); !isString {
		return "", ErrNotAvailable
	}
	return normalizeString(fmt.Sprint(value)), nil
}

func emptyNutrient(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case float64:
		return v == 0
	case int:
		return v == 0
	case bool:
		return !v
	default:
		return false
	}
}

// Keywords returns keywords as a tag list.
func (d *Data) Keywords() ([]string, error) {
	value, ok := d.field("keywords")
	if !ok || value == nil {
		return nil, ErrNotAvailable
	}
	var text string
	if list, isList := value.([]any); isList {
		parts := make([]string, 0, len(list))
		for _, item := range list {
			parts = append(parts, normalizeString(fmt.Sprint(item)))
		}
		text = strings.Join(parts, ", ")
	} else {
		text = normalizeString(fmt.Sprint(value))
	}
	return csvToTags(text), nil
}

// DietaryRestrictions returns suitableForDiet names.
func (d *Data) DietaryRestrictions() ([]string, error) {
	value, ok := d.field("suitableForDiet")
	if !ok || value == nil {
		return nil, ErrNotAvailable
	}
	list, isList := value.([]any)
	if !isList {
		list = []any{value}
	}
	var formatted []string
	for _, item := range list {
		if name := formatDietName(item); name != "" {
			formatted = append(formatted, name)
		}
	}
	return csvToTags(strings.Join(formatted, ", ")), nil
}

func (d *Data) first(keys ...string) (any, bool) {
	for _, key := range keys {
		if value, ok := d.field(key); ok {
			return value, true
		}
	}
	return nil, false
}

func (d *Data) field(key string) (any, bool) {
	if d == nil || d.recipe == nil {
		return nil, false
	}
	value, ok := d.recipe[key]
	return value, ok
}

func (d *Data) duration(key string) (int, bool) {
	value, ok := d.field(key)
	if !ok || value == nil {
		return 0, false
	}
	if text, isString := value.(string); isString {
		minutes, ok := getMinutes(text)
		return minutes, ok
	}
	if object, isObject := value.(map[string]any); isObject {
		if maximum := object["maxValue"]; maximum != nil {
			minutes, ok := getMinutes(fmt.Sprint(maximum))
			return minutes, ok
		}
	}
	return 0, false
}

func (d *Data) ratingField(key string) (any, bool) {
	value, ok := d.field("aggregateRating")
	if !ok || value == nil {
		if rating := findType(d.recipe, "AggregateRating"); rating != nil {
			value = rating
		}
	}
	object, isObject := value.(map[string]any)
	if !isObject {
		return nil, false
	}
	if id := stringValue(object["@id"]); id != "" {
		if referenced, found := d.ratings[id]; found {
			object = referenced
		}
	}
	result, found := object[key]
	return result, found
}

func joinValue(value any, separator string) string {
	if list, ok := value.([]any); ok {
		parts := make([]string, 0, len(list))
		for _, item := range list {
			parts = append(parts, fmt.Sprint(item))
		}
		return strings.Join(parts, separator)
	}
	return fmt.Sprint(value)
}

func stringValue(value any) string {
	if text, ok := value.(string); ok {
		return text
	}
	return ""
}

func flattenAnyList(items []any) []any {
	var out []any
	for _, item := range items {
		if list, ok := item.([]any); ok {
			out = append(out, list...)
		} else {
			out = append(out, item)
		}
	}
	return out
}

func ingredientString(item any) string {
	if text, ok := item.(string); ok {
		return text
	}
	if object, ok := item.(map[string]any); ok {
		types := fmt.Sprint(object["@type"])
		if strings.Contains(types, "PropertyValue") {
			value := fmt.Sprint(object["value"])
			name := fmt.Sprint(object["name"])
			unit := stringValue(object["unitText"])
			if unit == "" {
				unit = stringValue(object["unitCode"])
			}
			parts := []string{value}
			if unit != "" {
				parts = append(parts, unit)
			}
			parts = append(parts, name)
			var filtered []string
			for _, part := range parts {
				if part != "" && part != "<nil>" {
					filtered = append(filtered, part)
				}
			}
			return strings.TrimSpace(strings.Join(filtered, " "))
		}
	}
	return fmt.Sprint(item)
}

func instructionText(item any, mode Mode) []string {
	switch value := item.(type) {
	case string:
		return []string{value}
	case []any:
		var out []string
		for _, entry := range value {
			out = append(out, instructionText(entry, mode)...)
		}
		return out
	case map[string]any:
		typ := fmt.Sprint(value["@type"])
		if strings.Contains(typ, "HowToStep") && mode == MadameMode {
			name, nameOK := value["name"].(string)
			text, textOK := value["text"].(string)
			if nameOK && textOK && strings.TrimSpace(name) != "" && strings.TrimSpace(text) != "" && !strings.HasPrefix(text, strings.TrimRight(name, ".")) {
				return []string{strings.TrimSpace(name) + ": " + strings.TrimSpace(text)}
			}
		}
		var out []string
		if strings.Contains(typ, "HowToSection") {
			if mode != ChefkochMode {
				nameValue := value["name"]
				if nameValue == nil {
					nameValue = value["Name"]
				}
				if nameValue != nil {
					out = append(out, fmt.Sprint(nameValue))
				}
			}
			elements := value["itemListElement"]
			if elements != nil {
				out = append(out, instructionText(elements, mode)...)
			}
			return out
		}
		if strings.Contains(typ, "HowToStep") {
			textValue := value["text"]
			if mode == EinfachKochenMode {
				if list, ok := textValue.([]any); ok {
					parts := make([]string, 0, len(list))
					for _, part := range list {
						if text := strings.TrimSpace(fmt.Sprint(part)); text != "" {
							parts = append(parts, text)
						}
					}
					textValue = strings.Join(parts, ", ")
				}
			}
			text := fmt.Sprint(textValue)
			if text == "<nil>" {
				text = ""
			}
			if name, ok := value["name"].(string); ok && text != "" && !strings.HasPrefix(text, strings.TrimRight(name, ".")) {
				out = append(out, name)
			}
			if elements, ok := value["itemListElement"].(map[string]any); ok {
				value = elements
				textValue = value["text"]
				text = fmt.Sprint(textValue)
				if text == "<nil>" {
					text = ""
				}
			}
			if text != "" {
				out = append(out, text)
			}
			return out
		}
	}
	return nil
}

func schemaScriptRelevant(text string) bool {
	for _, marker := range []string{
		"Recipe", "recipe",
		"WebSite", "website",
		"Person", "person",
		"AggregateRating", "aggregaterating",
	} {
		if strings.Contains(text, marker) {
			return true
		}
	}
	return false
}

func stripCDATA(input string) string {
	input = strings.TrimSpace(input)
	input = strings.TrimPrefix(input, "//")
	input = strings.TrimSpace(input)
	input = strings.TrimPrefix(input, "<![CDATA[")
	input = strings.TrimSuffix(input, "]]>")
	input = strings.TrimSpace(input)
	input = strings.TrimSuffix(input, "//")
	return strings.TrimSpace(input)
}

func sanitizeJSON(input string) string {
	input = stripCDATA(input)
	if !jsonNeedsSanitize(input) {
		return input
	}
	var builder strings.Builder
	builder.Grow(len(input))
	inString := false
	escaped := false
	for _, r := range input {
		if !inString {
			if r == '"' {
				inString = true
			}
			if r < 0x20 && r != '\n' && r != '\r' && r != '\t' {
				continue
			}
			builder.WriteRune(r)
			continue
		}
		if escaped {
			builder.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' {
			builder.WriteRune(r)
			escaped = true
			continue
		}
		if r == '"' {
			inString = false
			builder.WriteRune(r)
			continue
		}
		switch r {
		case '\n':
			builder.WriteString(`\n`)
		case '\r':
			builder.WriteString(`\r`)
		case '\t':
			builder.WriteString(`\t`)
		default:
			if r < 0x20 {
				continue
			}
			builder.WriteRune(r)
		}
	}
	cleaned := builder.String()
	cleaned = trailingCommaPattern.ReplaceAllString(cleaned, "$1")
	return cleaned
}

func jsonNeedsSanitize(input string) bool {
	inString := false
	escaped := false
	for i := 0; i < len(input); i++ {
		c := input[i]
		if !inString {
			switch {
			case c == '"':
				inString = true
			case c == ',':
				j := i + 1
				for j < len(input) && (input[j] == ' ' || input[j] == '\t' || input[j] == '\n' || input[j] == '\r') {
					j++
				}
				if j < len(input) && (input[j] == '}' || input[j] == ']') {
					return true
				}
			case c < 0x20 && c != '\n' && c != '\r' && c != '\t':
				return true
			}
			continue
		}
		if escaped {
			escaped = false
			continue
		}
		if c == '\\' {
			escaped = true
			continue
		}
		if c == '"' {
			inString = false
			continue
		}
		if c < 0x20 {
			return true
		}
	}
	return false
}

var trailingCommaPattern = regexp.MustCompile(`,\s*([}\]])`)

var paulaDeenTrailingSemicolon = regexp.MustCompile(`};\s*</script>`)

// Image is one schema image candidate.
type Image struct {
	URL    string
	Width  int
	Height int
}

// Images returns all image candidates with dimensions when present.
func (d *Data) Images() []Image {
	value, ok := d.field("image")
	if !ok || value == nil {
		return nil
	}
	items, isList := value.([]any)
	if !isList {
		items = []any{value}
	}
	var out []Image
	for _, item := range items {
		image := Image{}
		switch entry := item.(type) {
		case string:
			image.URL = entry
		case map[string]any:
			image.URL = stringValue(entry["url"])
			image.Width = dimension(entry["width"])
			if image.Width == 0 {
				image.Width = dimension(entry["pixelWidth"])
			}
			image.Height = dimension(entry["height"])
			if image.Height == 0 {
				image.Height = dimension(entry["pixelHeight"])
			}
		}
		if image.URL != "" {
			out = append(out, image)
		}
	}
	return out
}

func dimension(value any) int {
	switch v := value.(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		var out int
		if _, err := fmt.Sscanf(v, "%d", &out); err == nil {
			return out
		}
	case map[string]any:
		for _, key := range []string{"value", "maxValue", "minValue"} {
			if candidate, ok := v[key]; ok {
				if parsed := dimension(candidate); parsed != 0 {
					return parsed
				}
			}
		}
	}
	return 0
}
