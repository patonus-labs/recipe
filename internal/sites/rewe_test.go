package sites

import (
	"reflect"
	"testing"
)

func TestReweEquipmentSplitsKitchenTools(t *testing.T) {
	ctx := testContext(t, `<html><body>
	<div>
		<h2>Utensilien</h2>
		<p class="kitchen-tools-entries">Sparschäler<span>, </span>Hobel<span>, </span></p>
	</div>
	</body></html>`)
	got := reweEquipment(ctx)
	want := []string{"Sparschäler", "Hobel"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}

func TestReweEquipmentWithoutHeadingIsEmpty(t *testing.T) {
	ctx := testContext(t, `<html><body><h2>Zutaten</h2></body></html>`)
	if got := reweEquipment(ctx); len(got) != 0 {
		t.Fatalf("equipment = %#v, want empty", got)
	}
}

func TestReweInstructionsFiltersSchrittLines(t *testing.T) {
	ctx := mixed1NewContext(t, `<html><head>
		<script type="application/ld+json">
		{"@context":"https://schema.org","@type":"Recipe","name":"Gemüse",
		 "recipeInstructions":[
			{"@type":"HowToStep","name":"Schritt 1","text":"Kochen."},
			{"@type":"HowToStep","name":"Schritt 2","text":"Servieren."}
		 ]}
		</script>
	</head></html>`)
	got := reweInstructions(ctx)
	want := "Kochen.\nServieren."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
