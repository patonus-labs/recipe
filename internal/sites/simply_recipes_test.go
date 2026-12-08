package sites

import "testing"

func TestSimplyRecipesInstructionsCombinesHeadingAndParagraphs(t *testing.T) {
	ctx := mixed1NewContext(t, `<div class="structured-project__steps">
		<ol>
			<li>
				<div>Heading: </div>
				<p>First part. </p>
				<p>Second part.</p>
			</li>
			<li>
				<div>Next: </div>
				<p>Third part.</p>
			</li>
		</ol>
	</div>`)
	got := simplyRecipesInstructions(ctx)
	want := "Heading: First part. Second part.\nNext: Third part."
	if got != want {
		t.Fatalf("instructions = %q, want %q", got, want)
	}
}
