package dom

import (
	"bytes"
	"strings"
	"testing"
)

// FuzzParseFiltered exercises the comment/style pre-filter and the HTML parser.
// Arbitrary bytes are valid HTML input, so parsing must never fail; the filter
// may only remove bytes, never invent or reorder them.
func FuzzParseFiltered(f *testing.F) {
	for _, seed := range []string{
		"",
		"<html></html>",
		`<html><head><style>.x{color:red}</style></head><body><!-- gone --><p>Hi</p></body></html>`,
		`<STYLE type="text/css">body{background:red}</STYLE><p>after</p>`,
		`<script>var x = "<!-- keep -->";</script><style>remove me</style>`,
		`<!-- unclosed comment`,
		`<style>unclosed style`,
		// Adversarial: repeated unclosed style tags used to make inertRanges
		// rescan the remaining document for every tag.
		strings.Repeat("<style>", 60000),
		`<style>content with </stylex> and </style ></style><p>tail</p>`,
		`<div title="a > b" data-x='<style>'>text</div>`,
		`<textarea><style>keep</style></textarea><p>after</p>`,
		`<noscript><!-- keep --><style>keep</style></noscript>`,
		`<plaintext><style>keep</style><!-- keep -->`,
		`<p a="unterminated`,
		string([]byte{0xff, 0xfe, '<', 'p', '>', 'x', 0x00, '<', '/', 'p', '>'}),
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 512<<10 {
			return
		}

		stripped := StripInert(input)
		if len(stripped) > len(input) {
			t.Fatalf("StripInert grew input from %d to %d bytes", len(input), len(stripped))
		}
		if !fuzzSubsequence(stripped, input) {
			t.Fatal("StripInert returned bytes that are not a subsequence of its input")
		}

		doc, err := ParseFiltered(input)
		if err != nil {
			t.Fatalf("ParseFiltered returned an error for arbitrary HTML: %v", err)
		}
		if doc == nil {
			t.Fatal("ParseFiltered returned nil document and nil error")
		}
		doc.CanonicalHref()
		doc.RootElement()
	})
}

// fuzzSubsequence reports whether smaller can be obtained by deleting bytes
// from larger. StripInert is specified as a removal filter, so this is its
// strongest cheap correctness property.
func fuzzSubsequence(smaller, larger []byte) bool {
	if len(smaller) > len(larger) {
		return false
	}
	position := 0
	for _, b := range smaller {
		index := bytes.IndexByte(larger[position:], b)
		if index < 0 {
			return false
		}
		position += index + 1
	}
	return true
}
