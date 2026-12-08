package sites

import "testing"

func TestChefJackOvensInstructionsUsesHeadedGroups(t *testing.T) {
	ctx := mixed1NewContext(t, `<div>
		<div class="wprm-recipe-instruction-group">
			<h4>Roast</h4>
			<ul class="wprm-recipe-instructions">
				<li class="wprm-recipe-instruction"><div class="wprm-recipe-instruction-text">One.</div></li>
			</ul>
		</div>
		<div class="wprm-recipe-instruction-group">
			<ul class="wprm-recipe-instructions">
				<li class="wprm-recipe-instruction"><div class="wprm-recipe-instruction-text">Skipped.</div></li>
			</ul>
		</div>
		<div class="wprm-recipe-instruction-group">
			<h4>Serve</h4>
			<ul class="wprm-recipe-instructions">
				<li class="wprm-recipe-instruction"><div class="wprm-recipe-instruction-text">Two.</div></li>
			</ul>
		</div>
	</div>`)
	got := chefJackOvensInstructions(ctx)
	want := "One.\nTwo."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestChefJackOvensInstructionsFallsBackToSchema(t *testing.T) {
	ctx := mixed1NewContext(t, `<html><head>
		<script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Pasta",
		 "recipeInstructions":[{"@type":"HowToStep","text":"From schema."}]}
		</script>
	</head><body>
		<div class="wprm-recipe-instruction-group">
			<ul class="wprm-recipe-instructions">
				<li class="wprm-recipe-instruction"><div class="wprm-recipe-instruction-text">Ignored.</div></li>
			</ul>
		</div>
	</body></html>`)
	got := chefJackOvensInstructions(ctx)
	want := "From schema."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
