package sites

import (
	"reflect"
	"testing"
)

func TestMagimixInstructionsRemovesStepNumberAndKeepsInnerLines(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="recipe-steps-content">
			<div class="recipe-step">
				<div class="recipe-step-title"><span class="step-number">1</span>Wash the vegetables.
Peel the cucumber.</div>
			</div>
			<div class="recipe-step">
				<div class="recipe-step-title"><span class="step-number">2</span>Serve.</div>
			</div>
		</div>
	</body></html>`)
	got := magimixInstructions(ctx)
	want := "Wash the vegetables.\nPeel the cucumber.\nServe."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestMagimixEquipmentSkipsEmptyParagraphs(t *testing.T) {
	ctx := testContext(t, `<html><body>
		<div class="recipe-equipment-content">
			<p> Extra Press or Juice filter </p>
			<p> </p>
		</div>
	</body></html>`)
	got := magimixEquipment(ctx)
	want := []string{"Extra Press or Juice filter"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("equipment = %#v, want %#v", got, want)
	}
}
