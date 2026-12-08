package sites

import "testing"

func TestShard5NRKMatAuthor(t *testing.T) {
	ctx := testContext(t, `<html><body><span class="caption-cite">Kilde: Chef Name</span></body></html>`)
	value, handled, err := nRKMatScraper.Fields["author"](ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Chef Name" {
		t.Fatalf("author = %#v, want %q", value, "Chef Name")
	}
}

func TestShard5NRKMatYieldsSwallowsSchemaError(t *testing.T) {
	ctx := testContext(t, `<html><body></body></html>`)
	value, handled, err := nRKMatScraper.Fields["yields"](ctx)
	if err != nil || !handled {
		t.Fatalf("yields: handled=%v err=%v", handled, err)
	}
	if value != "" {
		t.Fatalf("yields = %#v, want empty", value)
	}
}
