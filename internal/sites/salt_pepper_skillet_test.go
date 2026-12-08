package sites

import "testing"

func TestSaltPepperSkilletTitleMatchesPython(t *testing.T) {
	if got, want := saltPepperSkilletTitle("justin mcCHESNEY-wachs"), "Justin Mcchesney-Wachs"; got != want {
		t.Fatalf("title = %q, want %q", got, want)
	}
	if got, want := saltPepperSkilletTitle("o'neill abc123def"), "O'Neill Abc123Def"; got != want {
		t.Fatalf("title = %q, want %q", got, want)
	}
}
