// Package snapshot records phase-level eval results and checks for regressions.
package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/patonus-labs/recipe/eval/internal/compare"
	"github.com/patonus-labs/recipe/eval/internal/config"
	"github.com/patonus-labs/recipe/eval/internal/model"
)

// Snapshot is the committed regression baseline for one phase.
type Snapshot struct {
	Phase              string             `json:"phase"`
	CreatedAt          time.Time          `json:"created_at"`
	BaselineCommit     string             `json:"baseline_commit"`
	BaselineSHA256     string             `json:"baseline_sha256"`
	PortedSites        []string           `json:"ported_sites"`
	PassingFixtures    []string           `json:"passing_fixtures"`
	NoCriticalFixtures []string           `json:"no_critical_fixtures"`
	Critical           int                `json:"critical"`
	Major              int                `json:"major"`
	Minor              int                `json:"minor"`
	CaseErrors         map[string]int     `json:"case_errors"`
	Coverage           map[string]float64 `json:"coverage,omitempty"`
}

// Build records the currently ported sites and passing fixtures.
func Build(phase string, manifest *model.SiteManifest, baseline *model.CaptureManifest, cases []model.BaselineCase, results []compare.CaseResult, thresholds *config.Thresholds) Snapshot {
	hosts := make([]string, 0)
	ported := map[string]bool{}
	for _, site := range manifest.Sites {
		if site.Status != "ported" && site.Status != "verified" {
			continue
		}
		for _, host := range site.Hosts {
			hosts = append(hosts, host)
			ported[host] = true
		}
	}
	sort.Strings(hosts)
	passing := filterByHosts(PassingFixtures(results, thresholds), cases, ported)
	if passing == nil {
		passing = []string{}
	}
	out := Snapshot{
		Phase:              phase,
		CreatedAt:          time.Now().UTC(),
		BaselineCommit:     baseline.Upstream.Commit,
		BaselineSHA256:     baseline.BaselineSHA256,
		PortedSites:        hosts,
		PassingFixtures:    passing,
		NoCriticalFixtures: filterByHosts(noCriticalFixtures(results), cases, ported),
		CaseErrors:         map[string]int{},
	}
	for _, result := range results {
		out.Critical += result.Critical
		out.Major += result.Major
		out.Minor += result.Minor
		if result.ErrorType != "" {
			out.CaseErrors[result.ErrorType]++
		}
	}
	return out
}

// PassingFixtures returns fixture IDs that pass the configured field gate.
func PassingFixtures(results []compare.CaseResult, thresholds *config.Thresholds) []string {
	var out []string
	for _, result := range results {
		if GatePass(result, thresholds) {
			out = append(out, result.CaseID)
		}
	}
	sort.Strings(out)
	return out
}

// GatePass reports whether one case passes every configured field gate.
func GatePass(result compare.CaseResult, thresholds *config.Thresholds) bool {
	if result.Error != "" {
		return false
	}
	for _, field := range result.Fields {
		gate, ok := thresholds.Fields[field.Field]
		match := 0.95
		if ok && gate.Match > 0 {
			match = gate.Match
		}
		if field.Score < match {
			return false
		}
		switch field.Status {
		case "go_wrong", "go_missing", "go_extra", "python_missing",
			"python_extra", "error_difference", "timeout", "panic", "both_wrong":
			return false
		}
	}
	return true
}

// Check compares the current run to the previous phase snapshot and returns
// regression messages. New sites may still be failing; previously passing
// fixtures and previously ported hosts may not regress.
func Check(previous Snapshot, current Snapshot) []string {
	var problems []string
	passedNow := make(map[string]bool, len(current.PassingFixtures))
	for _, id := range current.PassingFixtures {
		passedNow[id] = true
	}
	for _, id := range previous.PassingFixtures {
		if !passedNow[id] {
			problems = append(problems, "previously passing fixture regressed: "+id)
		}
	}
	noCriticalNow := make(map[string]bool, len(current.NoCriticalFixtures))
	for _, id := range current.NoCriticalFixtures {
		noCriticalNow[id] = true
	}
	for _, id := range previous.NoCriticalFixtures {
		if !noCriticalNow[id] {
			problems = append(problems, "previously critical-clean fixture regressed: "+id)
		}
	}
	portedNow := make(map[string]bool, len(current.PortedSites))
	for _, host := range current.PortedSites {
		portedNow[host] = true
	}
	for _, host := range previous.PortedSites {
		if !portedNow[host] {
			problems = append(problems, "previously ported site disappeared: "+host)
		}
	}
	if len(current.Coverage) > 0 {
		for scope, previousCoverage := range previous.Coverage {
			currentCoverage, ok := current.Coverage[scope]
			if !ok {
				problems = append(problems, "coverage scope disappeared: "+scope)
				continue
			}
			if currentCoverage+0.01 < previousCoverage {
				problems = append(problems, fmt.Sprintf("coverage regressed for %s: %.2f -> %.2f", scope, previousCoverage, currentCoverage))
			}
		}
	}
	sort.Strings(problems)
	return problems
}

// Load reads a snapshot from disk.
func Load(path string) (Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Snapshot{}, err
	}
	var out Snapshot
	if err := json.Unmarshal(data, &out); err != nil {
		return Snapshot{}, fmt.Errorf("decode snapshot: %w", err)
	}
	return out, nil
}

// Write stores a snapshot as indented JSON.
func Write(path string, value Snapshot) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func noCriticalFixtures(results []compare.CaseResult) []string {
	var out []string
	for _, result := range results {
		if result.Critical == 0 && result.Error == "" {
			out = append(out, result.CaseID)
		}
	}
	sort.Strings(out)
	if out == nil {
		return []string{}
	}
	return out
}

func filterByHosts(ids []string, cases []model.BaselineCase, hosts map[string]bool) []string {
	byID := make(map[string]model.BaselineCase, len(cases))
	for _, c := range cases {
		byID[c.CaseID] = c
	}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if c, ok := byID[id]; ok && hosts[c.Host] {
			out = append(out, id)
		}
	}
	if out == nil {
		return []string{}
	}
	return out
}
