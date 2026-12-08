package sites

import "testing"

func TestCulyInstructionsConcatenatesStrippedTextNodes(t *testing.T) {
	ctx := shard4Context(t, `<html><body><ol>
<li>Spoel de <strong>pruimen</strong> goed schoon.</li>
<li>Voeg <em>suiker</em> en <em>citroensap</em> toe.</li>
</ol></body></html>`)

	got := shard4Field(t, culyScraper, "instructions", ctx)
	want := "Spoel depruimengoed schoon.\nVoegsuikerencitroensaptoe."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
