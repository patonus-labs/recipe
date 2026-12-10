// Package corpus discovers and hashes pinned eval fixtures and JSON data.
package corpus

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/patonus-labs/recipe/eval/internal/model"
)

// Discover walks the upstream tests/test_data tree and returns one case per
// .testhtml fixture. The URL is the host, matching the upstream test harness.
func Discover(root string) ([]model.Case, error) {
	testData := filepath.Join(root, "tests", "test_data")
	entries, err := os.ReadDir(testData)
	if err != nil {
		return nil, fmt.Errorf("read fixture root %s: %w", testData, err)
	}

	var cases []model.Case
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		host := entry.Name()
		hostDir := filepath.Join(testData, host)
		files, err := os.ReadDir(hostDir)
		if err != nil {
			return nil, fmt.Errorf("read host fixtures %s: %w", hostDir, err)
		}
		for _, file := range files {
			if file.IsDir() || !strings.HasSuffix(file.Name(), ".testhtml") {
				continue
			}
			htmlPath := filepath.Join(hostDir, file.Name())
			expectedPath := strings.TrimSuffix(htmlPath, ".testhtml") + ".json"
			if _, err := os.Stat(expectedPath); err != nil {
				if os.IsNotExist(err) {
					continue
				}
				return nil, fmt.Errorf("stat expected fixture for %s: %w", htmlPath, err)
			}
			sum, err := hashFile(htmlPath)
			if err != nil {
				return nil, err
			}
			stem := strings.TrimSuffix(file.Name(), ".testhtml")
			cases = append(cases, model.Case{
				ID:           host + "/" + stem,
				Host:         host,
				URL:          host,
				HTMLPath:     htmlPath,
				ExpectedPath: expectedPath,
				HTMLSHA256:   sum,
			})
		}
	}
	sort.Slice(cases, func(i, j int) bool { return cases[i].ID < cases[j].ID })
	if len(cases) == 0 {
		return nil, fmt.Errorf("no fixtures found under %s", testData)
	}
	return cases, nil
}

func hashFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func SHA256File(path string) (string, error) { return hashFile(path) }

// BuildLock hashes every fixture and expected file referenced by cases.
func BuildLock(root string, lock model.UpstreamLock, cases []model.Case) (model.FixtureLock, error) {
	seen := map[string]bool{}
	var files []model.FixtureFile
	add := func(path string) error {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if seen[rel] {
			return nil
		}
		seen[rel] = true
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files = append(files, model.FixtureFile{
			Path:   rel,
			SHA256: hex.EncodeToString(sum[:]),
			Bytes:  int64(len(data)),
		})
		return nil
	}
	for _, c := range cases {
		if err := add(c.HTMLPath); err != nil {
			return model.FixtureLock{}, err
		}
		if err := add(c.ExpectedPath); err != nil {
			return model.FixtureLock{}, err
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	combined := sha256.New()
	for _, f := range files {
		fmt.Fprintf(combined, "%s\x00%s\x00%d\n", f.Path, f.SHA256, f.Bytes)
	}
	return model.FixtureLock{
		Repo:     lock.Repo,
		Commit:   lock.FixtureRevision,
		Root:     lock.FixtureRoot,
		Files:    files,
		Combined: hex.EncodeToString(combined.Sum(nil)),
	}, nil
}

func WriteJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}

func ReadJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func WriteCases(path string, cases []model.Case) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	enc := json.NewEncoder(file)
	enc.SetEscapeHTML(false)
	for _, c := range cases {
		if err := enc.Encode(c); err != nil {
			return err
		}
	}
	return nil
}

func ReadCases(path string) ([]model.Case, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var cases []model.Case
	dec := json.NewDecoder(file)
	for {
		var c model.Case
		err := dec.Decode(&c)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		cases = append(cases, c)
	}
	return cases, nil
}
