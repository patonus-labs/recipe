package sites

import "testing"

func TestHassanChefTitleMatchesPythonTitleCase(t *testing.T) {
	got := hassanChefTitle("mobasir O'CONNOR-smyth 2nd place")
	want := "Mobasir O'Connor-Smyth 2Nd Place"
	if got != want {
		t.Fatalf("title = %q, want %q", got, want)
	}
}

func TestHassanChefAuthorTitleCasesSchemaName(t *testing.T) {
	ctx := shard4Context(t, `<!doctype html><html><head><script type="application/ld+json">
{"@context":"https://schema.org","@type":"Recipe","name":"Test","author":{"@type":"Person","name":"MOBASIR HASSAN"}}
</script></head><body></body></html>`)

	got := shard4Field(t, hassanChefScraper, "author", ctx)
	want := "Mobasir Hassan"
	if got != want {
		t.Fatalf("author = %q, want %q", got, want)
	}
}
