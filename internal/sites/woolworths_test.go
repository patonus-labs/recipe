package sites

import (
	"os"
	"testing"
)

func TestWoolworthsFieldsFixtures(t *testing.T) {
	cases := []struct {
		fixture   string
		wantTitle string
		wantDesc  string
	}{
		{
			fixture:   "../../testdata/sites/woolworths.com.au/honey-jumbles.html",
			wantTitle: "Honey Jumbles",
			wantDesc:  "An old fashioned favourite, this customer honey jumble recipe is made with just a few ingredients and topped with the traditional white and pink icing.",
		},
		{
			fixture:   "../../testdata/sites/woolworths.com.au/homemade-pizza-sauce.html",
			wantTitle: "Homemade Pizza Sauce",
			wantDesc:  "Make the best homemade pizza with this delicious pizza sauce recipe, rich in tomato and herbs. You can also toss it through pasta for a bold tomato pasta sauce.",
		},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			html, err := os.ReadFile(tc.fixture)
			if err != nil {
				t.Fatal(err)
			}
			ctx := testContext(t, string(html))
			value, handled, err := woolworthsScraper.Fields["title"](ctx)
			if err != nil || !handled {
				t.Fatalf("title: handled=%v err=%v", handled, err)
			}
			if value != tc.wantTitle {
				t.Fatalf("title = %#v, want %q", value, tc.wantTitle)
			}
			value, handled, err = woolworthsScraper.Fields["description"](ctx)
			if err != nil || !handled {
				t.Fatalf("description: handled=%v err=%v", handled, err)
			}
			if value != tc.wantDesc {
				t.Fatalf("description = %#v, want %q", value, tc.wantDesc)
			}
		})
	}
}

func TestWoolworthsDescriptionMissingNextDataFallsBack(t *testing.T) {
	ctx := testContext(t, `<html><head>
	<script type="application/ld+json">{"@context":"https://schema.org","@type":"Recipe","name":"Soup Recipe | Woolworths","description":"Try our easy to follow Soup recipe."}</script>
	</head><body></body></html>`)
	value, handled, err := woolworthsScraper.Fields["title"](ctx)
	if err != nil || !handled {
		t.Fatalf("title: handled=%v err=%v", handled, err)
	}
	if value != "Soup" {
		t.Fatalf("title = %#v", value)
	}
	_, handled, err = woolworthsScraper.Fields["description"](ctx)
	if err != nil || handled {
		t.Fatalf("description: handled=%v err=%v, want handled=false", handled, err)
	}
}
