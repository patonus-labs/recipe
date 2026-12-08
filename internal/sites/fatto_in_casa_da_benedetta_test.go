package sites

import (
	"reflect"
	"testing"
)

func TestFattoInCasaDaBenedettaInstructionsNormalizesSteps(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="step">
			<div class="content"><span><p>Mix &amp; bake.</p></span></div>
		</div>
		<div class="step"><div class="content"><p>  Serve   warm. </p></div></div>
	</body></html>`)
	got := fattoInCasaDaBenedettaInstructions(ctx)
	want := "Mix & bake.\nServe warm."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestFattoInCasaDaBenedettaEquipmentDeduplicatesRawText(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<p class="name">Casseruola</p>
		<p class="name">Frusta</p>
		<p class="name">Casseruola</p>
	</body></html>`)
	got := fattoInCasaDaBenedettaEquipment(ctx)
	want := []string{"Casseruola", "Frusta"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
