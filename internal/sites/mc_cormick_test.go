package sites

import "testing"

func TestMcCormickInstructionsDropStepLines(t *testing.T) {
	ctx := testContext(t, `<html><head><script type="application/ld+json">
	{"@context":"https://schema.org","@type":"Recipe","name":"Seeds",
	 "recipeIngredient":[],
	 "recipeInstructions":[
	  {"@type":"HowToStep","text":"Step 1: mix"},
	  {"@type":"HowToStep","text":"Bake it"},
	  {"@type":"HowToStep","text":"STEP 2: cool"},
	  {"@type":"HowToStep","text":"Serve"}
	 ]}
	</script></head><body></body></html>`)
	value, handled, err := mcCormickInstructions(ctx)
	if err != nil || !handled {
		t.Fatalf("instructions: handled=%v err=%v", handled, err)
	}
	if value != "Bake it\nServe" {
		t.Fatalf("instructions = %#v, want %q", value, "Bake it\nServe")
	}
}
