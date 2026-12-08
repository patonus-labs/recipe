package sites

import "testing"

func TestAlbertHeijnInstructionsFiltersStepHeadings(t *testing.T) {
	ctx := mixed1NewContext(t, `<html><head>
		<script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Pasta",
		 "recipeInstructions":[
			{"@type":"HowToStep","name":"stap 1","text":"Mix."},
			{"@type":"HowToStep","name":"Stap 2","text":"Bake."}
		 ]}
		</script>
	</head></html>`)
	got := albertHeijnInstructions(ctx)
	want := "Mix.\nBake."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
