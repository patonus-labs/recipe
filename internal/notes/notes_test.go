package notes

import "testing"

func assertNotes(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d notes %q, want %d %q", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("note %d = %q, want %q (all: %q)", i, got[i], want[i], got)
		}
	}
}

func TestExtractWPRM(t *testing.T) {
	html := []byte(`
<html><body>
<div class="wprm-recipe-notes">
  <span>First note</span>
  <div class="wprm-recipe-notes-header"><h3>Notes</h3></div>
  <p>Second <strong>note</strong></p>
  <ul>
    <li>Leaf one</li>
    <li>Label
      <ul>
        <li>Nested one</li>
        <li>Nested two</li>
      </ul>
    </li>
  </ul>
  <ol>
    <li>Ordered</li>
  </ol>
  <div class="wprm-recipe-nutrition">
    <span>Calories: 100</span>
  </div>
  <div class="wrapper"><p>Wrapped paragraph</p></div>
  <div><em>Inline-only div</em></div>
</div>
</body></html>`)

	got, err := Extract(html)
	if err != nil {
		t.Fatal(err)
	}
	assertNotes(t, got, []string{
		"First note",
		"Second note",
		"Leaf one",
		"Label",
		"Nested one",
		"Nested two",
		"Ordered",
		"Wrapped paragraph",
		"Inline-only div",
	})
}

func TestExtractTasty(t *testing.T) {
	html := []byte(`
<html><body>
<div class="tasty-recipes-notes">
  <p>First tasty note</p>
  <ul>
    <li>List note</li>
    <li>Parent label
      <ul><li>Child note</li></ul>
    </li>
  </ul>
  <p>Last <em>note</em></p>
</div>
</body></html>`)

	got, err := Extract(html)
	if err != nil {
		t.Fatal(err)
	}
	assertNotes(t, got, []string{
		"First tasty note",
		"List note",
		"Child note",
		"Last note",
	})
}

func TestExtractEmptyPage(t *testing.T) {
	got, err := Extract([]byte(`<html><body><p>No recipe notes here.</p></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %q, want no notes", got)
	}
}

func TestExtractNestedList(t *testing.T) {
	html := []byte(`
<div class="wprm-recipe-notes">
  <ul>
    <li>Top</li>
    <li>Sauce
      <ol>
        <li>Stir</li>
        <li>Simmer</li>
      </ol>
    </li>
  </ul>
</div>`)

	got, err := Extract(html)
	if err != nil {
		t.Fatal(err)
	}
	assertNotes(t, got, []string{"Top", "Sauce", "Stir", "Simmer"})
}

func TestExtractWPRMNutritionAndHeaderExcluded(t *testing.T) {
	html := []byte(`
<div class="wprm-recipe-notes">
  <div class="wprm-nutrition-label-container"><p>Calories 250</p></div>
  <div class="wprm-recipe-section-header"><p>Recipe Notes</p></div>
  <p>Actual note</p>
</div>`)

	got, err := Extract(html)
	if err != nil {
		t.Fatal(err)
	}
	assertNotes(t, got, []string{"Actual note"})
}

func TestExtractSkipsStyleAndScriptText(t *testing.T) {
	html := []byte(`
<div class="wprm-recipe-notes">
  <div>Visible note<style>.note { color: red; }</style><script>alert(1)</script></div>
</div>`)

	got, err := Extract(html)
	if err != nil {
		t.Fatal(err)
	}
	assertNotes(t, got, []string{"Visible note"})
}

func TestExtractPrefersWPRM(t *testing.T) {
	html := []byte(`
<div class="wprm-recipe-notes"><p>WPRM note</p></div>
<div class="tasty-recipes-notes"><p>Tasty note</p></div>`)

	got, err := Extract(html)
	if err != nil {
		t.Fatal(err)
	}
	assertNotes(t, got, []string{"WPRM note"})
}

func TestNormalizeString(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{name: "entities", in: "  A &amp; B  ", want: "A & B"},
		{name: "escaped tags", in: "&lt;b&gt;bold&lt;/b&gt;", want: "bold"},
		{name: "double parens", in: "((note))", want: "(note)"},
		{name: "single double paren", in: "((note", want: "((note"},
		{name: "spaces", in: "a\u00a0\u200bb\r\n\tc", want: "a b c"},
		{name: "mojibake", in: "a\u00c2\u00a0b", want: "a b"},
		{name: "encoded apostrophe", in: "u0026#039;", want: "'"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := normalizeString(test.in); got != test.want {
				t.Fatalf("normalizeString(%q) = %q, want %q", test.in, got, test.want)
			}
		})
	}
}
