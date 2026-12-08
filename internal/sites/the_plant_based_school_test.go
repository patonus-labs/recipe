package sites

import "testing"

func TestThePlantBasedSchoolInstructionsUseDirectSpans(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div class="wprm-recipe-instruction-text">
		<span>One <strong>bold</strong> step. </span>
		<div><span>Nested span is ignored.</span></div>
		<span>Two.</span>
	</div>
	</body></html>`)
	got := thePlantBasedSchoolInstructions(ctx)
	want := "One bold step. \nTwo."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
