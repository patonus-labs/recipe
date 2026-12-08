package sites

import "testing"

func TestSizzlingEatsInstructionsPreserveWhitespace(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="wprm-recipe-instruction-text"><span>First step. </span></div>
	<div class="wprm-recipe-instruction-text">Second step.</div>
	</body></html>`)
	got := sizzlingEatsInstructions(ctx)
	want := "First step. \nSecond step."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
