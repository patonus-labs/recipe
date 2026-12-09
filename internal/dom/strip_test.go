package dom

import "testing"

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
