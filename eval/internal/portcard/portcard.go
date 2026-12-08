// Package portcard builds the per-site implementation brief used by porting
// agents.
package portcard

import (
	"fmt"
	"sort"

	"github.com/patonus-labs/recipe/eval/internal/model"
)

// Card is the implementation brief for one upstream scraper class.
type Card struct {
	PythonClass       string     `json:"python_class"`
	PythonModule      string     `json:"python_module"`
	Hosts             []string   `json:"hosts"`
	Status            string     `json:"status"`
	ImplementedFields []string   `json:"implemented_fields"`
	KnownBugs         []string   `json:"known_bugs,omitempty"`
	Fixtures          []string   `json:"fixtures"`
	Cases             []CaseCard `json:"cases"`
}

// CaseCard is one fixture's baseline values and errors.
type CaseCard struct {
	CaseID    string               `json:"case_id"`
	URL       string               `json:"url"`
	HTMLPath  string               `json:"html_path"`
	Schema    bool                 `json:"schema_present"`
	OpenGraph bool                 `json:"opengraph_present"`
	Expected  map[string]any       `json:"expected"`
	Fields    map[string]FieldCard `json:"fields"`
}

// FieldCard is the Python baseline for one public method.
type FieldCard struct {
	Implemented   bool         `json:"implemented"`
	ImplementedBy string       `json:"implemented_by,omitempty"`
	Value         any          `json:"value,omitempty"`
	Error         *model.Error `json:"error,omitempty"`
}

// Build returns a port card for the class or an error when it is not found.
func Build(class string, sites *model.SiteManifest, cases []model.BaselineCase) (*Card, error) {
	var site *model.Site
	for i := range sites.Sites {
		if sites.Sites[i].PythonClass == class {
			site = &sites.Sites[i]
			break
		}
	}
	if site == nil {
		return nil, fmt.Errorf("site class %q not found", class)
	}
	hosts := make(map[string]bool, len(site.Hosts))
	for _, host := range site.Hosts {
		hosts[host] = true
	}
	card := &Card{
		PythonClass:       site.PythonClass,
		PythonModule:      site.PythonModule,
		Hosts:             append([]string(nil), site.Hosts...),
		Status:            site.Status,
		ImplementedFields: append([]string(nil), site.ImplementedFields...),
		KnownBugs:         append([]string(nil), site.KnownBugs...),
		Fixtures:          append([]string(nil), site.Fixtures...),
	}
	sort.Strings(card.Fixtures)
	for _, c := range cases {
		if !hosts[c.Host] {
			continue
		}
		fields := make(map[string]FieldCard, len(c.Fields))
		for name, f := range c.Fields {
			card := FieldCard{
				Implemented: f.Implemented,
				Value:       f.Value,
				Error:       f.Error,
			}
			if f.ImplementedBy != nil {
				card.ImplementedBy = *f.ImplementedBy
			}
			fields[name] = card
		}
		card.Cases = append(card.Cases, CaseCard{
			CaseID:    c.CaseID,
			URL:       c.URL,
			HTMLPath:  c.HTMLPath,
			Schema:    c.SchemaPresent,
			OpenGraph: c.OpenGraphPresent,
			Expected:  c.Expected,
			Fields:    fields,
		})
	}
	sort.Slice(card.Cases, func(i, j int) bool { return card.Cases[i].CaseID < card.Cases[j].CaseID })
	return card, nil
}
