package sites

import "testing"

func TestPlatingPixelsAuthorReadsNextTextNode(t *testing.T) {
	ctx := testContext(t, `<html><body><p><strong>Author:</strong> Matt Ivan</p></body></html>`)
	value, handled, err := platingPixelsAuthor(ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Matt Ivan" {
		t.Fatalf("author = %#v", value)
	}
}

func TestPlatingPixelsAuthorFallsBack(t *testing.T) {
	ctx := testContext(t, `<html><body><p>No author marker.</p></body></html>`)
	value, handled, err := platingPixelsAuthor(ctx)
	if err != nil || !handled {
		t.Fatalf("author: handled=%v err=%v", handled, err)
	}
	if value != "Plating Pixels" {
		t.Fatalf("author = %#v", value)
	}
}
