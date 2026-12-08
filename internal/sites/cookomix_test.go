package sites

import "testing"

func TestCookomixInstructionsReadsDirectChildren(t *testing.T) {
	ctx := mixed1NewContext(t, `<div class="instructions dsb-select">
		<h2>Pastry</h2>
		<div><h2>Ignored</h2></div>
		<ol>
			<li>Step one</li>
			<li>Step two<ol><li>Nested</li></ol></li>
		</ol>
	</div>`)
	got := cookomixInstructions(ctx)
	want := "Pastry\nStep one\nStep twoNested\nNested"
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}

func TestCookomixInstructionsHandlesNestedList(t *testing.T) {
	ctx := mixed1NewContext(t, `<div class="instructions dsb-select">
		<ol><li>Only</li></ol>
	</div>`)
	got := cookomixInstructions(ctx)
	want := "Only"
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
