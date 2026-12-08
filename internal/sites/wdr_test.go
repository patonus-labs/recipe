package sites

import (
	"reflect"
	"testing"
)

func TestWDRFields(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<meta property="og:title" content="Kürbis-Tarte">
	<meta name="Description" content="A tasty tart.">
	</head><body>
	<picture><source srcset="/images/tarte.jpg"><img src="/fallback.jpg"></picture>
	<h2>Zutaten</h2>
	<p>Für den Teig</p>
	<div><ul><li>300 g Mehl</li><li>1 Ei</li></ul></div>
	<h2>Zutaten für den Belag</h2>
	<div><ul><li>2 Eier</li></ul></div>
	<h2>Zubereitung</h2>
	<div><ul><li>Mix.</li><li>Bake.</li></ul></div>
	<p>Serve.</p>
	<h2>Andere</h2>
	<div><p>Ignore.</p></div>
	</body></html>`)

	check := func(field string, want any) {
		t.Helper()
		fn := wDRScraper.Fields[field]
		if fn == nil {
			t.Fatalf("missing field %q", field)
		}
		value, handled, err := fn(ctx)
		if err != nil || !handled {
			t.Fatalf("%s: handled=%v err=%v", field, handled, err)
		}
		if !reflect.DeepEqual(value, want) {
			t.Fatalf("%s = %#v, want %#v", field, value, want)
		}
	}

	check("title", "Kürbis-Tarte")
	check("description", "A tasty tart.")
	check("site_name", "WDR")
	check("image", "https://www1.wdr.de/images/tarte.jpg")
	check("ingredients", []string{"300 g Mehl", "1 Ei", "2 Eier"})
	check("instructions", "Mix.\nBake.\nServe.")
}
