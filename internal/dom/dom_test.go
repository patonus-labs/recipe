package dom

import "testing"

func TestDocumentHelpers(t *testing.T) {
	html := []byte(`<html lang="fr"><head><link rel="canonical" href="/recipe"><script type="application/ld+json">{"@type":"Recipe"}</script></head><body><p class="x">Hello <b>world</b></p><p class="x">Two</p></body></html>`)
	doc, err := Parse(html)
	if err != nil {
		t.Fatal(err)
	}
	if !doc.Contains("Recipe") {
		t.Fatal("Contains missed marker")
	}
	root := doc.RootElement()
	if got := NodeAttr(root, "lang"); got != "fr" {
		t.Fatalf("lang = %q", got)
	}
	if got := doc.CanonicalHref(); got != "/recipe" {
		t.Fatalf("canonical = %q", got)
	}
	if got := doc.Text("p"); got != "Hello world" {
		t.Fatalf("Text = %q", got)
	}
	if got := doc.Texts("p"); len(got) != 2 || got[1] != "Two" {
		t.Fatalf("Texts = %v", got)
	}
	if got := doc.Attr("p", "class"); got != "x" {
		t.Fatalf("Attr = %q", got)
	}
	if got := doc.Attrs("p", "class"); len(got) != 2 || got[0] != "x" {
		t.Fatalf("Attrs = %v", got)
	}
	if !doc.Has("p") {
		t.Fatal("Has = false")
	}
	script := doc.Selection("script")
	if got := NodeAttr(script.Get(0), "type"); got != "application/ld+json" {
		t.Fatalf("script type = %q", got)
	}
	if got := NodeText(script.Get(0)); got != `{"@type":"Recipe"}` {
		t.Fatalf("script text = %q", got)
	}
	if got := JoinText(doc.Selection("p")); got != "Hello world" {
		t.Fatalf("JoinText = %q", got)
	}
	paragraph := doc.Selection("p")
	if got := doc.Find(paragraph, "b").Text(); got != "world" {
		t.Fatalf("Find = %q", got)
	}
	nodes := doc.TextNodes(paragraph)
	if len(nodes) != 2 || nodes[0] != "Hello " || nodes[1] != "world" {
		t.Fatalf("TextNodes = %#v", nodes)
	}
	if got := SplitStepLines([]string{" one ", "", "two"}); len(got) != 2 || got[1] != "two" {
		t.Fatalf("SplitStepLines = %#v", got)
	}
}

func TestParseFiltered(t *testing.T) {
	html := []byte(`<html><head><style>.x { color: red; }</style></head><body><!-- gone --><p class="x">Hello</p><script>var s = "<!-- keep -->";</script></body></html>`)
	doc, err := ParseFiltered(html)
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.Text("style"); got != "" {
		t.Fatalf("style text = %q", got)
	}
	if got := doc.Text("p"); got != "Hello" {
		t.Fatalf("p text = %q", got)
	}
	if got := doc.Text("script"); got != `var s = "<!-- keep -->";` {
		t.Fatalf("script text = %q", got)
	}
}
