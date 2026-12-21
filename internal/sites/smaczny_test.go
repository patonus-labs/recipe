package sites

import (
	"os"
	"strings"
	"testing"

	"github.com/patonus-labs/recipe/internal/schema"
)

func TestSmacznyInstructionsFixtures(t *testing.T) {
	tests := []struct {
		name      string
		path      string
		wantCount int
		wantFirst string
		wantLast  string
	}{
		{
			name:      "apple cake",
			path:      "../../testdata/sites/smaczny.pl/pulchna-szarlotka.html",
			wantCount: 3,
			wantFirst: "Jabłka obrać i pokroić w ósemki. Smażyć z cukrem około 15 minut. Ostudzić, dodać kisiel w proszku i dokładnie wymieszać.",
			wantLast:  "Połowę ciasta wylać na wysmarowaną tłuszczem prostokątną formę o wymiarach 25 na 36 cm i wstawić do nagrzanego piekarnika do 180 st. C na 15 minut. Na podpieczone ciasto wyłożyć jabłka i przykryć pozostałym ciastem. Całość piec przez 45 minut. Ostudzić i posypać cukrem pudrem.",
		},
		{
			name:      "snickers cheesecake",
			path:      "../../testdata/sites/smaczny.pl/sernik-snickers.html",
			wantCount: 3,
			wantFirst: "Do mąki pszennej dodać cukier, jajko, masło i proszek do pieczenia. Wszystko razem wymieszać i zagnieść ciasto. Włożyć do wyłożonej papierem do pieczenia prostokątnej formy o wymiarach 25 na 36 cm. Piec około 12 minut w temperaturze 180 st. C.",
			wantLast:  "Na jeszcze ciepły sernik wyłożyć ciepły karmel, a na nim wyłożyć pokrojone orzechy włoskie. Puszkę mleka skondensowanego słodzonego należy wcześniej ugotować. Puszkę należy włożyć do dużego garnka z wodą i gotować pod przykryciem na średnim ogniu przez 3 godziny. Puszka ma być cały czas zakryta wodą.",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data, err := os.ReadFile(test.path)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(data))
			value, handled, err := smacznyScraper.Fields["instructions"](ctx)
			if err != nil || !handled {
				t.Fatalf("instructions: handled=%v err=%v", handled, err)
			}
			steps, ok := value.([]schema.Instruction)
			if !ok {
				t.Fatalf("instructions type = %T", value)
			}
			if len(steps) != test.wantCount {
				t.Fatalf("step count = %d, want %d", len(steps), test.wantCount)
			}
			if steps[0].Text != test.wantFirst {
				t.Fatalf("first step = %q, want %q", steps[0].Text, test.wantFirst)
			}
			if steps[len(steps)-1].Text != test.wantLast {
				t.Fatalf("last step = %q, want %q", steps[len(steps)-1].Text, test.wantLast)
			}
			for _, step := range steps {
				if step.Kind != "step" {
					t.Fatalf("step kind = %q for %q", step.Kind, step.Text)
				}
				if strings.ContainsAny(step.Text, "\r\n") {
					t.Fatalf("step contains line break: %q", step.Text)
				}
				if strings.Contains(strings.ToLower(step.Text), "smacznego") {
					t.Fatalf("sign-off leaked into steps: %q", step.Text)
				}
			}
		})
	}
}
