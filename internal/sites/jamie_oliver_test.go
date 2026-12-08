package sites

import "testing"

func TestShard5JamieOliverInstructions(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<h2>Ingredients</h2>
		<div><h2>Method</h2><div><ol>
			<li>Mix <b>well</b>.</li>
			<li>Bake.</li>
		</ol></div></div>
	</body></html>`)
	if got, want := jamieOliverInstructions(ctx), "Mix well.\nBake."; got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
