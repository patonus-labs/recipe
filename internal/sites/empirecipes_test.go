package sites

import "testing"

func TestEmpirecipesInstructionsFiltersStepLines(t *testing.T) {
	ctx := mixed1NewContext(t, `<html><head>
		<script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Biscuits",
		 "recipeInstructions":[
			{"@type":"HowToStep","name":"Step 1","text":"Mix."},
			{"@type":"HowToStep","name":"Step 2","text":"Bake."}
		 ]}
		</script>
	</head></html>`)
	got := empirecipesInstructions(ctx)
	want := "Mix.\nBake."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
