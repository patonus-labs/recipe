package sites

import "testing"

func TestAdrianasBestRecipesInstructionsGroups(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="wprm-recipe-instruction-group">
			<ul>
				<li class="wprm-recipe-instruction"> Mix <strong>well</strong>. </li>
				<li class="wprm-recipe-instruction"> </li>
			</ul>
		</div>
		<div class="wprm-recipe-instruction-group">
			<ul><li class="wprm-recipe-instruction"><span>Bake.</span></li></ul>
		</div>
	</body></html>`)
	got := adrianasBestRecipesInstructions(ctx)
	want := "Mixwell.\nBake."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
