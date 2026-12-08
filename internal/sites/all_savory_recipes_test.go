package sites

import "testing"

func TestAllSavoryRecipesInstructionsFiltersStepLines(t *testing.T) {
	ctx := mixed1NewContext(t, `<html><head>
		<script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Pasta",
		 "recipeInstructions":[
			{"@type":"HowToStep","name":"Step 1","text":"Boil pasta."},
			{"@type":"HowToStep","text":"Mix sauce."},
			{"@type":"HowToStep","name":"Step 2","text":"Serve."}
		 ]}
		</script>
	</head></html>`)
	got := allSavoryRecipesInstructions(ctx)
	want := "Boil pasta.\nMix sauce.\nServe."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
