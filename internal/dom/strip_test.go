package dom

import (
	"strings"
	"testing"
)

func TestStripInert(t *testing.T) {
	input := []byte(`<html><head><style>.a { color: red; }</style><script>var x = "<!-- keep -->";</script></head><body><!-- remove --><p>Hi</p></body></html>`)
	want := `<html><head><style></style><script>var x = "<!-- keep -->";</script></head><body><p>Hi</p></body></html>`
	if got := string(StripInert(input)); got != want {
		t.Fatalf("StripInert = %q, want %q", got, want)
	}
}

func TestStripInertNoChanges(t *testing.T) {
	input := []byte(`<html><body><p>Hello</p></body></html>`)
	got := StripInert(input)
	if len(got) != len(input) || &got[0] != &input[0] {
		t.Fatal("StripInert copied an unchanged document")
	}
}

func TestStripInertUnclosedRawText(t *testing.T) {
	tests := []string{
		`<style>.x{color:red}<!-- keep -->`,
		`<script>var x = "<!-- keep -->";`,
		`<plaintext><!-- keep --><style>keep</style>`,
		`<textarea><style>keep</style><!-- keep -->`,
	}
	for _, input := range tests {
		if got := string(StripInert([]byte(input))); got != input {
			t.Fatalf("StripInert(%q) = %q, want the input unchanged", input, got)
		}
	}
}

func TestStripInertManyUnclosedStyles(t *testing.T) {
	input := []byte(strings.Repeat("<style>", 60000))
	if got := StripInert(input); len(got) != len(input) {
		t.Fatalf("StripInert removed %d bytes from unclosed style input", len(input)-len(got))
	}
}

func TestStripInertMixedCaseStyle(t *testing.T) {
	t.Parallel()
	for _, input := range []string{
		`<html><head><Style>.a{color:red}</Style></head><body><h1>Title</h1></body></html>`,
		`<html><head><sTyLe>.a{color:red}</sTyLe></head><body><h1>Title</h1></body></html>`,
		`<html><head><STYLE>.a{color:red}</STYLE></head><body><h1>Title</h1></body></html>`,
	} {
		got := string(StripInert([]byte(input)))
		if strings.Contains(got, "color:red") {
			t.Fatalf("StripInert(%q) = %q, style contents remain", input, got)
		}
	}
}
