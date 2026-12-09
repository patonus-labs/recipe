package normalize

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// isPythonSpace reports whether r is whitespace according to Python's
// str.isspace / Unicode-mode re \s. That set is Unicode White_Space plus the
// C0 information separators U+001C..U+001F, which Go's unicode.IsSpace omits.
func isPythonSpace(r rune) bool {
	return unicode.IsSpace(r) || (r >= 0x1c && r <= 0x1f)
}

// pythonTrim mirrors Python's str.strip().
func pythonTrim(s string) string {
	return strings.TrimFunc(s, isPythonSpace)
}

// collapsed reports whether s already has no leading/trailing whitespace and
// no whitespace runs other than single ASCII spaces.
func collapsed(s string) bool {
	previousSpace := false
	for i, r := range s {
		if !isPythonSpace(r) {
			previousSpace = false
			continue
		}
		if r != ' ' || i == 0 || previousSpace {
			return false
		}
		previousSpace = true
	}
	return true
}

// collapseWhitespace mirrors re.sub(r"\s+", " ", s) in Unicode mode.
func collapseWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	inSpace := false
	for _, r := range s {
		if isPythonSpace(r) {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
			continue
		}
		inSpace = false
		b.WriteRune(r)
	}
	return b.String()
}

// decimalDigitValue returns the numeric value of a Unicode decimal digit.
// Every range in unicode.Digit starts at a zero digit and contains a whole
// number of 0-9 blocks, so the offset modulo ten is the digit's value.
func decimalDigitValue(r rune) (int, bool) {
	for _, table := range []*unicode.RangeTable{unicode.Digit} {
		for _, rr := range table.R16 {
			if r >= rune(rr.Lo) && r <= rune(rr.Hi) && (r-rune(rr.Lo))%rune(rr.Stride) == 0 {
				return int(r-rune(rr.Lo)) % 10, true
			}
		}
		for _, rr := range table.R32 {
			if r >= rune(rr.Lo) && r <= rune(rr.Hi) && (r-rune(rr.Lo))%rune(rr.Stride) == 0 { //nolint:gosec // Unicode range values fit in rune.
				return int(r-rune(rr.Lo)) % 10, true //nolint:gosec // Unicode range values fit in rune.
			}
		}
	}
	return 0, false
}

// asciiDigits rewrites Unicode decimal digits as ASCII digits.
func asciiDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if '0' <= r && r <= '9' {
			b.WriteRune(r)
			continue
		}
		if v, ok := decimalDigitValue(r); ok {
			b.WriteByte(byte('0' + v)) //nolint:gosec // v is 0..9.
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// validUnderscores drops underscores that Python would accept between digits
// and reports whether any invalid underscore remains.
func validUnderscores(s string) (string, bool) {
	var b strings.Builder
	b.Grow(len(s))
	runes := []rune(s)
	for i, r := range runes {
		if r != '_' {
			b.WriteRune(r)
			continue
		}
		prevDigit := i > 0 && isASCIIDigit(runes[i-1])
		nextDigit := i+1 < len(runes) && isASCIIDigit(runes[i+1])
		if !prevDigit || !nextDigit {
			return "", false
		}
	}
	return b.String(), true
}

func isASCIIDigit(r rune) bool { return r >= '0' && r <= '9' }

// parsePythonInt mirrors int(s) for a string in base ten, including Python's
// acceptance of surrounding whitespace, a sign, underscores between digits,
// and Unicode decimal digits.
func parsePythonInt(s string) (int, bool) {
	s = pythonTrim(s)
	if s == "" {
		return 0, false
	}
	sign := 1
	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			sign = -1
		}
		s = s[1:]
		if s == "" {
			return 0, false
		}
	}
	s = asciiDigits(s)
	for _, r := range s {
		if !isASCIIDigit(r) && r != '_' {
			return 0, false
		}
	}
	s, ok := validUnderscores(s)
	if !ok || s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return sign * n, true
}

// parsePythonFloat mirrors float(s) for the numeric forms the normalization
// helpers can encounter, including Unicode digits and underscores between
// digits. It intentionally accepts Go's extra hexadecimal-float syntax too,
// which upstream never exercises.
func parsePythonFloat(s string) (float64, error) {
	trimmed := pythonTrim(s)
	if trimmed == "" {
		return 0, fmt.Errorf("normalize: could not convert string to float: %q", s)
	}
	normalized := asciiDigits(trimmed)
	normalized, ok := validUnderscores(normalized)
	if !ok {
		return 0, fmt.Errorf("normalize: could not convert string to float: %q", s)
	}
	unsigned := strings.TrimPrefix(strings.TrimPrefix(normalized, "+"), "-")
	if len(unsigned) >= 2 && unsigned[0] == '0' && (unsigned[1] == 'x' || unsigned[1] == 'X') {
		// Go's ParseFloat accepts hexadecimal floats; Python's float does not.
		return 0, fmt.Errorf("normalize: could not convert string to float: %q", s)
	}
	f, err := strconv.ParseFloat(normalized, 64)
	if err != nil {
		// Python returns inf for overflowing decimal strings.
		if errors.Is(err, strconv.ErrRange) {
			return f, nil
		}
		return 0, fmt.Errorf("normalize: could not convert string to float: %q", s)
	}
	return f, nil
}

// pythonFloatString approximates Python's str(float), including the trailing
// ".0" for integer-valued floats in fixed notation and the scientific
// notation thresholds used by CPython's repr.
func pythonFloatString(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	case f == 0:
		if math.Signbit(f) {
			return "-0.0"
		}
		return "0.0"
	}

	scientific := strconv.FormatFloat(f, 'e', -1, 64)
	exp := 0
	if i := strings.IndexAny(scientific, "eE"); i >= 0 {
		exp, _ = strconv.Atoi(scientific[i+1:])
	}
	if exp < -4 || exp >= 16 {
		return scientific
	}
	out := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(out, ".") {
		out += ".0"
	}
	return out
}

// pythonStr approximates Python's str() for the value shapes accepted by the
// yield helpers.
func pythonStr(v any) string {
	switch x := v.(type) {
	case nil:
		return "None"
	case string:
		return x
	case bool:
		if x {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(x)
	case int8:
		return strconv.FormatInt(int64(x), 10)
	case int16:
		return strconv.FormatInt(int64(x), 10)
	case int32:
		return strconv.FormatInt(int64(x), 10)
	case int64:
		return strconv.FormatInt(x, 10)
	case uint:
		return strconv.FormatUint(uint64(x), 10)
	case uint8:
		return strconv.FormatUint(uint64(x), 10)
	case uint16:
		return strconv.FormatUint(uint64(x), 10)
	case uint32:
		return strconv.FormatUint(uint64(x), 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case float32:
		return pythonFloatString(float64(x))
	case float64:
		return pythonFloatString(x)
	default:
		return fmt.Sprint(v)
	}
}
