package normalize

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

// FuzzMinutes exercises the duration grammar: Python-style ints and floats,
// ISO 8601 durations and date-times, unicode fractions, ranges, and arbitrary
// malformed text. The property is that parsing never panics and never reports
// both a successful parse and an error.
func FuzzMinutes(f *testing.F) {
	for _, seed := range []string{
		"",
		"90",
		"-90",
		"+90",
		" 90 ",
		"1_000",
		"١٢٣",
		"1 hour 15 mins",
		"1h and 15mins",
		"3h10m",
		"1.5 hours",
		"2 days",
		"1½ hours",
		"1 1/2 hours",
		"15 - 20 minutes",
		"15 to 20 minutes",
		"Pá-Pum",
		"PT0M",
		"PT1H",
		"PT2H10M",
		"PT0H9M30S",
		"PT0.5S",
		"PT90S",
		"P0DT1H10M",
		"P2024-01-02T03:04:05",
		"P2024W011",
		"P0001-01-01T00:00:00Z",
		"not a time at all",
		"999999999999999999999999999999999999999999999999 hours",
		"1e999 seconds",
		"1/0 hours",
		"½ ⅓ ¼ ⅕ ⅙ ⅛",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}

		minutes, ok, err := Minutes(input)
		if err != nil && ok {
			t.Fatalf("Minutes(%q) = (%d, true, %v), want ok=false with an error", input, minutes, err)
		}
	})
}

// FuzzFraction exercises decimal, unicode, mixed-number, and ratio parsing.
// Invalid input must always be reported as ErrInvalidFraction, not as an
// arbitrary error or a panic.
func FuzzFraction(f *testing.F) {
	for _, seed := range []string{
		"",
		"0",
		"0.5",
		"-1.5",
		".5",
		"1 1/2",
		"1 3/4",
		"1/2",
		"3/4",
		"1/0",
		"0/0",
		"1/2/3",
		"1 1/2 3/4",
		"½",
		"1½",
		"1 ½",
		"⅓",
		"1⅔",
		"abc",
		"1/2 cup",
		"nan",
		"inf",
		"1e999",
		"١/٢",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 1024 {
			return
		}

		_, err := Fraction(input)
		if err != nil && !errors.Is(err, ErrInvalidFraction) {
			t.Fatalf("Fraction(%q) error = %v, want ErrInvalidFraction", input, err)
		}
	})
}

// FuzzString exercises upstream normalize_string: repeated entity decoding,
// tag stripping, whitespace collapsing, and the doubled-parentheses rule.
func FuzzString(f *testing.F) {
	for _, seed := range []string{
		"",
		"  1   cup\tflour\n",
		"<b>Bold</b> &amp; <i>italic</i>",
		"&amp;lt;p&amp;gt;x&amp;lt;/p&amp;gt;",
		"&amp;amp;lt;",
		"&amp;#039;",
		"u0026#039;quoted",
		"((a)) and ((b))",
		"a < b > c",
		"\u00c2\u00a0weird \u200bzero\u200bwidth",
		"\x1cfoo\x1f",
		// Adversarial: each pass decodes one layer, which made the upstream
		// unescape loop quadratic. The pass budget must keep this bounded.
		"&" + strings.Repeat("amp;", 60000),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if !utf8.ValidString(input) {
			// The public API accepts UTF-8. Arbitrary bytes are covered by the
			// HTML fuzz targets; normalize_string's semantics are defined on
			// Unicode strings.
			return
		}
		if len(input) > 512<<10 {
			return
		}

		got := String(input)
		if !collapsed(got) || pythonTrim(got) != got {
			t.Fatalf("String(%d bytes) did not return collapsed, trimmed text: %q", len(input), got)
		}
		if strings.ContainsAny(got, "\r\n\t\u00a0\u200b") {
			t.Fatalf("String(%d bytes) left control whitespace in %q", len(input), got)
		}
	})
}

// FuzzYields exercises yield normalization. Any non-empty string must produce
// a label rather than an error; the empty string is the only absence case.
func FuzzYields(f *testing.F) {
	for _, seed := range []string{
		"",
		"5",
		"1",
		"1.5",
		"02 servings",
		"4 to 6 servings",
		"Serves 4 to 6",
		"12 TO 15 cookies",
		"12-15",
		"12 - 15 cookies",
		"gluten-free 4-6 cookies",
		"makes 12",
		"2 dozen cookies",
		"2 batches of brownies",
		"750g",
		"1 kg dough",
		"16 oz",
		"2 lb",
		"500ml",
		"1 1/2 cups",
		"1/2 dozen",
		"one dozen",
		"1 taquito",
		"2 taquitos",
		"1 hamburger bun",
		"½ cup",
		"serves 4–6",
		"😀",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		if len(input) > 4096 {
			return
		}

		yield, err := Yields(input)
		if input == "" {
			if !errors.Is(err, ErrEmptyYield) {
				t.Fatalf("Yields(%q) error = %v, want ErrEmptyYield", input, err)
			}
			return
		}
		if err != nil {
			t.Fatalf("Yields(%q) returned an error: %v", input, err)
		}
		if yield == "" {
			t.Fatalf("Yields(%q) returned an empty label", input)
		}
	})
}
