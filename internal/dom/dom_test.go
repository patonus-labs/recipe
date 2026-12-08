package dom

import "testing"

func TestParseHelpers(t *testing.T) {
	doc, err := Parse([]byte(`<html><body><div class="x"><a href="/one">One</a><a href="/two">Two</a></div><p>  text </p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Text("div.x a:first-of-type"); got != "One" {
		t.Fatalf("Text = %q", got)
	}
	if got := doc.Attr("div.x a:first-of-type", "href"); got != "/one" {
		t.Fatalf("Attr = %q", got)
	}
	got := doc.Texts("div.x a")
	if len(got) != 2 || got[0] != "One" || got[1] != "Two" {
		t.Fatalf("Texts = %v", got)
	}
	if !doc.Has("p") || doc.Has("missing") {
		t.Fatal("Has mismatch")
	}
	if got := doc.HTML("div.x"); got != `<a href="/one">One</a><a href="/two">Two</a>` {
		t.Fatalf("HTML = %q", got)
	}
}
