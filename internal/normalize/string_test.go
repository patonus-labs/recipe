package normalize

import (
	"reflect"
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"  1   cup\tflour\n", "1 cup flour"},
		{"<b>Bold</b> &amp; <i>italic</i>", "Bold & italic"},
		{"<p>text</p>\n<p>more</p>", "text more"},
		{"Hello<br/>world", "Helloworld"},
		{"a < b > c", "a c"},
		{"<script>alert(1)</script>", "alert(1)"},
		{"a <b", "a <b"},
		{"< >", ""},

		{"&lt;b&gt;bold&lt;/b&gt;", "bold"},
		{"&amp;lt;p&amp;gt;x&amp;lt;/p&amp;gt;", "x"},
		{"&amp;amp;lt;", "<"},
		{"&amp;nbsp;", ""},
		{"a&nbsp;b", "a b"},
		{"a&nbsp;b&amp;c", "a b&c"},
		{"&copy", "©"},
		{"&amp", "&"},
		{"&ampx", "&x"},
		{"&notanentity;", "¬anentity;"},
		{"&#39;quoted&#39;", "'quoted'"},
		{"&#x27;quoted&#x27;", "'quoted'"},
		{"\u00a0nbsp\u00a0", "nbsp"},
		{"\u00c2\u00a0weird", "weird"},
		{"\u200bzero\u200bwidth", "zerowidth"},
		{"\r\nline\r\n", "line"},
		{"line\nbreak", "line break"},
		{"a  b   c", "a b c"},
		{"\x1cfoo\x1f", "foo"},

		// Upstream replaces this fragment after entity unescaping.
		{"u0026#039;quoted", "'quoted"},
		{"&u0026#039;", "&'"},
		{"&amp;#039;", "'"},

		// Both halves must be present before doubled parentheses unwrap.
		{"((paren))", "(paren)"},
		{"((a)) and ((b))", "(a) and (b)"},
		{"((a)) and (b))", "(a) and (b)"},
		{"((only", "((only"},
		{"only))", "only))"},

		{"", ""},
		{"  ", ""},
	}

	for _, test := range tests {
		if got := String(test.input); got != test.want {
			t.Errorf("String(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestDecodeHTMLEntities(t *testing.T) {
	if got := DecodeHTMLEntities("&amp;lt;p&amp;gt;x&amp;lt;/p&amp;gt;"); got != "<p>x</p>" {
		t.Fatalf("DecodeHTMLEntities = %q, want %q", got, "<p>x</p>")
	}

	const layers = 1000
	input := "&" + strings.Repeat("amp;", layers)
	want := "&" + strings.Repeat("amp;", layers-maxHTMLEntityPasses)
	if got := DecodeHTMLEntities(input); got != want {
		t.Fatalf("DecodeHTMLEntities decoded %d layers, want %d", strings.Count(input, "amp;")-strings.Count(got, "amp;"), maxHTMLEntityPasses)
	}
}

func TestCSVTags(t *testing.T) {
	tests := []struct {
		input     string
		want      []string
		wantLower []string
	}{
		{"a,b,c", []string{"a", "b", "c"}, []string{"a", "b", "c"}},
		{" A, a ,, B ", []string{"A", "B"}, []string{"a", "b"}},
		{"one,ONE,two", []string{"one", "two"}, []string{"one", "two"}},
		{" x , X ,y ", []string{"x", "y"}, []string{"x", "y"}},
		{"", []string{}, []string{}},
		{",", []string{}, []string{}},
	}

	for _, test := range tests {
		if got := CSVTags(test.input, false); !reflect.DeepEqual(got, test.want) {
			t.Errorf("CSVTags(%q, false) = %#v, want %#v", test.input, got, test.want)
		}
		if got := CSVTags(test.input, true); !reflect.DeepEqual(got, test.wantLower) {
			t.Errorf("CSVTags(%q, true) = %#v, want %#v", test.input, got, test.wantLower)
		}
	}
}

func TestDietName(t *testing.T) {
	tests := []struct {
		input any
		want  string
		ok    bool
	}{
		// Ported from the upstream format_diet_name tests.
		{"https://schema.org/VeganDiet", "Vegan Diet", true},
		{"http://schema.org/LowFatDiet", "Low Fat Diet", true},
		{"VegetarianDiet", "Vegetarian Diet", true},
		{"GlutenFreeDiet", "Gluten Free Diet", true},
		{map[string]any{"@type": "Diet", "name": "Mediterranean"}, "Mediterranean", true},
		{map[string]any{"@type": "Diet", "name": "Vegan"}, "Vegan", true},
		{map[string]any{"@type": "Diet", "name": "https://schema.org/VeganDiet"}, "Vegan Diet", true},
		{map[string]any{"@type": "Diet"}, "", false},
		{nil, "", false},
		{42, "", false},
		{"https://schema.org/", "", false},

		// Additional upstream behavior.
		{"DiabeticDiet", "Diabetic Diet", true},
		{"HalalDiet", "Halal Diet", true},
		{"HinduDiet", "Hindu Diet", true},
		{"KosherDiet", "Kosher Diet", true},
		{"LowCalorieDiet", "Low Calorie Diet", true},
		{"LowLactoseDiet", "Low Lactose Diet", true},
		{"LowSaltDiet", "Low Salt Diet", true},
		{"VeganDiet", "Vegan Diet", true},
		{" schema x VeganDiet y ", "Vegan Diet", true},
		{"Mediterranean", "Mediterranean", true},
		{"42", "42", true},
		{"  ", "", false},
		{"", "", false},
		{"https://schema.org/schema.org/VeganDiet", "Vegan Diet", true},
		{map[string]string{"name": "VeganDiet"}, "Vegan Diet", true},
		{map[string]any{"name": 42}, "", false},
		{map[string]any{}, "", false},
	}

	for _, test := range tests {
		got, ok := DietName(test.input)
		if got != test.want || ok != test.ok {
			t.Errorf("DietName(%#v) = (%q, %v), want (%q, %v)", test.input, got, ok, test.want, test.ok)
		}
	}
}
