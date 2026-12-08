package sites

import (
	"reflect"
	"testing"
)

func TestWikiCookbookFields(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<h1 id="firstHeading">Cookbook:Test Dish</h1>
	<table>
		<tr><th>Time</th><td>1 hour 5 minutes</td></tr>
		<tr><th>Servings</th><td>4</td></tr>
	</table>
	<a class="mw-file-description" href="/wiki/File:Test.jpg"><img src="//img.test/test.jpg"></a>
	<div class="mw-parser-output">
		<p><span id="displaytitle">Skipped</span> navigation</p>
		<p>Intro <b>text</b>.</p>
		<h2 id="Ingredients">Ingredients</h2>
		<ul><li> 1 cup flour </li></ul>
		<h2 id="Procedure">Procedure</h2>
		<ol><li>Mix.</li><li>Bake.</li></ol>
		<div id="toc">Contents</div>
		<p>After toc</p>
	</div>
	</body></html>`)

	for field, want := range map[string]any{
		"title":        "Test Dish",
		"description":  "Intro text.",
		"image":        "//img.test/test.jpg",
		"ingredients":  []string{"1 cup flour"},
		"instructions": "Mix.\nBake.",
		"site_name":    "Wikibooks",
		"total_time":   65,
		"yields":       "4 servings",
	} {
		value, handled, err := wikiCookbookScraper.Fields[field](ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if !reflect.DeepEqual(value, want) {
			t.Fatalf("%s = %#v, want %#v", field, value, want)
		}
	}
}
