// Package manifest loads and validates the site and bug manifests.
package manifest

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/patonus-labs/recipe/eval/internal/corpus"
	"github.com/patonus-labs/recipe/eval/internal/model"
)

var statuses = map[string]bool{
	"not_started": true,
	"in_progress": true,
	"ported":      true,
	"verified":    true,
	"excluded":    true,
}

var bugStatuses = map[string]bool{
	"must_reproduce": true,
	"reproduced":     true,
	"diverged":       true,
	"pending_site":   true,
	"env_specific":   true,
	"fixed":          true,
	"wontfix":        true,
}

func Load(path string) (*model.SiteManifest, error) {
	var m model.SiteManifest
	if err := corpus.ReadJSON(path, &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func LoadBugs(dir string) ([]model.Bug, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var bugs []model.Bug
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		var bug model.Bug
		if err := corpus.ReadJSON(filepath.Join(dir, entry.Name()), &bug); err != nil {
			return nil, fmt.Errorf("%s: %w", entry.Name(), err)
		}
		bugs = append(bugs, bug)
	}
	sort.Slice(bugs, func(i, j int) bool { return bugs[i].ID < bugs[j].ID })
	return bugs, nil
}

func Validate(m *model.SiteManifest, bugs []model.Bug, baselineCommit string) []string {
	var problems []string
	hosts := map[string]string{}
	bugIDs := map[string]bool{}
	for _, b := range bugs {
		if b.ID == "" {
			problems = append(problems, "bug entry with empty id")
			continue
		}
		if bugIDs[b.ID] {
			problems = append(problems, "duplicate bug id "+b.ID)
		}
		bugIDs[b.ID] = true
		if !bugStatuses[b.PortStatus] {
			problems = append(problems, fmt.Sprintf("bug %s has invalid port_status %q", b.ID, b.PortStatus))
		}
		if baselineCommit != "" && b.BaselineCommit != "" && b.BaselineCommit != baselineCommit {
			problems = append(problems, fmt.Sprintf("bug %s baseline_commit does not match lock", b.ID))
		}
		if b.PortStatus == "fixed" && len(b.Fixes) == 0 {
			problems = append(problems, fmt.Sprintf("bug %s is fixed without fixes", b.ID))
		}
		for _, fix := range b.Fixes {
			if fix.CaseID == "" || fix.Field == "" {
				problems = append(problems, fmt.Sprintf("bug %s has an incomplete fix", b.ID))
			}
		}
	}
	for i, site := range m.Sites {
		if len(site.Hosts) == 0 {
			problems = append(problems, fmt.Sprintf("site %d has no hosts", i))
		}
		for _, host := range site.Hosts {
			if prev, ok := hosts[host]; ok {
				problems = append(problems, fmt.Sprintf("host %s appears in %s and %s", host, prev, site.PythonClass))
			}
			hosts[host] = site.PythonClass
		}
		if !statuses[site.Status] {
			problems = append(problems, fmt.Sprintf("%s has invalid status %q", site.PythonClass, site.Status))
		}
		genericSchemaOnly := true
		for _, field := range site.ImplementedFields {
			if field != "host" {
				genericSchemaOnly = false
				break
			}
		}
		if (site.Status == "ported" || site.Status == "verified") && site.GoFile == "" && !genericSchemaOnly {
			problems = append(problems, fmt.Sprintf("%s is %s without go_file", site.PythonClass, site.Status))
		}
		if (site.Status == "ported" || site.Status == "verified") && len(site.Fixtures) == 0 {
			problems = append(problems, fmt.Sprintf("%s is %s without fixtures", site.PythonClass, site.Status))
		}
		for _, id := range site.KnownBugs {
			if !bugIDs[id] {
				problems = append(problems, fmt.Sprintf("%s references missing bug %s", site.PythonClass, id))
			}
		}
		if site.Status == "excluded" && (site.Reason == "" || site.Review == "") {
			problems = append(problems, fmt.Sprintf("%s is excluded without reason/review", site.PythonClass))
		}
	}
	return problems
}

func Write(path string, m *model.SiteManifest) error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}
