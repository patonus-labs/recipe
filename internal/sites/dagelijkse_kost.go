package sites

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
)

var dagelijkseKostScraper = &Scraper{
	Fields: map[string]FieldFunc{
		"canonical_url": dagelijkseKostCanonicalURL,
		"instructions":  dagelijkseKostInstructionsField,
	},
}

func dagelijkseKostCanonicalURL(ctx *Context) (any, bool, error) {
	if ctx == nil {
		return "", true, nil
	}
	if ctx.Schema != nil {
		if id, ok := ctx.Schema.Raw()["@id"].(string); ok && strings.HasPrefix(id, "http") {
			return id, true, nil
		}
	}
	return ctx.URL, true, nil
}

func dagelijkseKostInstructionsField(ctx *Context) (any, bool, error) {
	return dagelijkseKostInstructions(ctx), true, nil
}

func dagelijkseKostInstructions(ctx *Context) string {
	if ctx == nil || ctx.Schema == nil {
		return ""
	}
	short := ctx.Schema.Instructions()
	first := strings.Split(short, "\n")[0]
	if first == "" {
		return short
	}
	distance := len([]rune(first)) / 5
	if distance > 3 {
		distance = 3
	}
	for _, candidate := range dagelijkseKostInstructionCandidates(ctx) {
		firstCandidate, ok := candidate["0"]
		if !ok {
			continue
		}
		text, ok := firstCandidate.(string)
		if !ok || dagelijkseKostLevenshtein(first, text) > distance {
			continue
		}
		parsed, ok := dagelijkseKostParseInstructions(candidate)
		if !ok || parsed == "" {
			continue
		}
		return parsed
	}
	return short
}

func dagelijkseKostInstructionCandidates(ctx *Context) []map[string]any {
	if ctx == nil || ctx.DOM == nil {
		return nil
	}
	scripts := ctx.DOM.Selections("script")
	if scripts == nil {
		return nil
	}
	var data []any
	scripts.Each(func(_ int, script *goquery.Selection) {
		text := script.Text()
		if !strings.Contains(text, "self.__next_f.push") {
			return
		}
		start := strings.Index(text, ":[")
		end := strings.LastIndex(text, `"`)
		if start == -1 || end == -1 || start >= end {
			return
		}
		content, ok := dagelijkseKostUnescape(text[start+1 : end])
		if !ok {
			return
		}
		var decoded any
		if err := json.Unmarshal([]byte(content), &decoded); err != nil {
			return
		}
		if items, ok := decoded.([]any); ok {
			data = append(data, items...)
		}
	})
	var out []map[string]any
	dagelijkseKostFindInstructions(data, &out)
	return out
}

func dagelijkseKostFindInstructions(data any, out *[]map[string]any) {
	switch value := data.(type) {
	case map[string]any:
		for key, item := range value {
			if key == "instructions" {
				if instructions, ok := item.(map[string]any); ok {
					*out = append(*out, instructions)
				}
				continue
			}
			dagelijkseKostFindInstructions(item, out)
		}
	case []any:
		for _, item := range value {
			dagelijkseKostFindInstructions(item, out)
		}
	}
}

func dagelijkseKostParseInstructions(instructions map[string]any) (string, bool) {
	keys := make([]string, 0, len(instructions))
	for key := range instructions {
		if _, err := strconv.Atoi(key); err != nil {
			return "", false
		}
		keys = append(keys, key)
	}
	// Python sorts the keys numerically before joining.
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0; j-- {
			left, _ := strconv.Atoi(keys[j-1])
			right, _ := strconv.Atoi(keys[j])
			if left <= right {
				break
			}
			keys[j-1], keys[j] = keys[j], keys[j-1]
		}
	}
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		text, ok := instructions[key].(string)
		if !ok {
			return "", false
		}
		lines = append(lines, text)
	}
	return strings.Join(lines, "\n"), true
}

func dagelijkseKostLevenshtein(first, second string) int {
	a := []rune(first)
	b := []rune(second)
	if len(a) == 0 {
		return len(b)
	}
	previous := make([]int, len(b)+1)
	current := make([]int, len(b)+1)
	for j := range previous {
		previous[j] = j
	}
	for i := 1; i <= len(a); i++ {
		current[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			deletion := previous[j] + 1
			insertion := current[j-1] + 1
			substitution := previous[j-1] + cost
			best := deletion
			if insertion < best {
				best = insertion
			}
			if substitution < best {
				best = substitution
			}
			current[j] = best
		}
		previous, current = current, previous
	}
	return previous[len(b)]
}

// dagelijkseKostUnescape mirrors Python's latin-1/backslashreplace +
// unicode-escape round trip used by the upstream parser.
func dagelijkseKostUnescape(input string) (string, bool) {
	var out strings.Builder
	out.Grow(len(input))
	for i := 0; i < len(input); {
		if input[i] != '\\' {
			r, size := utf8.DecodeRuneInString(input[i:])
			out.WriteRune(r)
			i += size
			continue
		}
		if i+1 >= len(input) {
			out.WriteByte('\\')
			break
		}
		escape := input[i+1]
		switch escape {
		case '\\', '\'', '"':
			out.WriteByte(escape)
			i += 2
		case 'a':
			out.WriteByte('\a')
			i += 2
		case 'b':
			out.WriteByte('\b')
			i += 2
		case 'f':
			out.WriteByte('\f')
			i += 2
		case 'n':
			out.WriteByte('\n')
			i += 2
		case 'r':
			out.WriteByte('\r')
			i += 2
		case 't':
			out.WriteByte('\t')
			i += 2
		case 'v':
			out.WriteByte('\v')
			i += 2
		case '\n':
			i += 2
		case 'x':
			r, next, ok := dagelijkseKostHexEscape(input, i+2, 2)
			if !ok {
				out.WriteByte('\\')
				out.WriteByte(escape)
				i += 2
				continue
			}
			out.WriteRune(r)
			i = next
		case 'u':
			r, next, ok := dagelijkseKostHexEscape(input, i+2, 4)
			if !ok {
				out.WriteByte('\\')
				out.WriteByte(escape)
				i += 2
				continue
			}
			out.WriteRune(r)
			i = next
		case 'U':
			r, next, ok := dagelijkseKostHexEscape(input, i+2, 8)
			if !ok {
				out.WriteByte('\\')
				out.WriteByte(escape)
				i += 2
				continue
			}
			out.WriteRune(r)
			i = next
		default:
			if escape >= '0' && escape <= '7' {
				end := i + 1
				for end < len(input) && end < i+4 && input[end] >= '0' && input[end] <= '7' {
					end++
				}
				value, err := strconv.ParseUint(input[i+1:end], 8, 32)
				if err != nil {
					out.WriteByte('\\')
					i++
					continue
				}
				out.WriteRune(rune(value)) //nolint:gosec // octal escape is at most three digits
				i = end
				continue
			}
			// Python keeps the backslash for unknown escape sequences.
			out.WriteByte('\\')
			out.WriteByte(escape)
			i += 2
		}
	}
	return out.String(), true
}

func dagelijkseKostHexEscape(input string, start, digits int) (rune, int, bool) {
	end := start + digits
	if end > len(input) {
		return 0, start, false
	}
	value, err := strconv.ParseUint(input[start:end], 16, 32)
	if err != nil {
		return 0, start, false
	}
	return rune(value), end, true //nolint:gosec // value is a Unicode code point parsed from a hex escape
}
