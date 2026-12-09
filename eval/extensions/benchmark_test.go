package extensions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/patonus-labs/recipe"
	"github.com/patonus-labs/recipe/eval/internal/manifest"
)

func BenchmarkRCPRFixtures(b *testing.B) {
	root := filepath.Clean(filepath.Join("..", ".."))
	m, err := manifest.Load("manifest.json")
	if err != nil {
		b.Fatal(err)
	}
	for _, site := range m.Sites {
		site := site
		if len(site.Hosts) == 0 {
			continue
		}
		host := site.Hosts[0]
		urls := fixtureURLs(b, root, site.Fixtures)
		cases := make([]struct {
			html []byte
			url  string
		}, 0, len(site.Fixtures))
		var total int64
		for _, fixture := range site.Fixtures {
			html, err := os.ReadFile(filepath.Join(root, fixture))
			if err != nil {
				b.Fatal(err)
			}
			total += int64(len(html))
			cases = append(cases, struct {
				html []byte
				url  string
			}{html: html, url: urls[fixture]})
		}
		b.Run(host, func(b *testing.B) {
			b.SetBytes(total)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for _, c := range cases {
					if _, err := recipe.Scrape(c.html, c.url); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}
