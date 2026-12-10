// Command scrapergen generates site metadata and scaffolds site files.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type fragment struct {
	PythonClass       string   `json:"python_class"`
	PythonModule      string   `json:"python_module"`
	Hosts             []string `json:"hosts"`
	Fixtures          []string `json:"fixtures"`
	ImplementedFields []string `json:"implemented_fields"`
	Overrides         []string `json:"overrides"`
	SchemaMode        string   `json:"schema_mode"`
	CanonicalHost     string   `json:"canonical_host"`
	SkipBestImage     bool     `json:"skip_best_image"`
	GoFile            string   `json:"go_file"`
}

type aggregateSite struct {
	PythonClass       string   `json:"python_class"`
	PythonModule      string   `json:"python_module"`
	Hosts             []string `json:"hosts"`
	Fixtures          []string `json:"fixtures"`
	ImplementedFields []string `json:"implemented_fields"`
	SchemaMode        string   `json:"schema_mode,omitempty"`
	CanonicalHost     string   `json:"canonical_host,omitempty"`
	SkipBestImage     bool     `json:"skip_best_image,omitempty"`
	GoFile            string   `json:"go_file,omitempty"`
}

type aggregate struct {
	Sites []aggregateSite `json:"sites"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: scrapergen <registry|scaffold|check> [flags]")
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "registry":
		err = runRegistry(os.Args[2:])
	case "scaffold":
		err = runScaffold(os.Args[2:])
	case "check":
		err = runCheck(os.Args[2:])
	default:
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "scrapergen:", err)
		os.Exit(1)
	}
}

func runRegistry(args []string) error {
	fs := flag.NewFlagSet("registry", flag.ContinueOnError)
	dir := fs.String("dir", "sites.d", "fragment directory")
	registry := fs.String("registry", "internal/sites/registry.go", "registry output")
	aggregatePath := fs.String("aggregate", "sites.json", "aggregate output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	sites, err := load(*dir)
	if err != nil {
		return err
	}
	if err := writeRegistry(*registry, sites); err != nil {
		return err
	}
	return writeAggregate(*aggregatePath, sites)
}

func runCheck(args []string) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	dir := fs.String("dir", "sites.d", "fragment directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	_, err := load(*dir)
	return err
}

func runScaffold(args []string) error {
	fs := flag.NewFlagSet("scaffold", flag.ContinueOnError)
	dir := fs.String("dir", "sites.d", "fragment directory")
	class := fs.String("class", "", "Python class name")
	force := fs.Bool("force", false, "overwrite an existing file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *class == "" {
		return errors.New("--class is required")
	}
	sites, err := load(*dir)
	if err != nil {
		return err
	}
	var found *aggregateSite
	for i := range sites {
		if sites[i].PythonClass == *class {
			found = &sites[i]
			break
		}
	}
	if found == nil {
		return fmt.Errorf("class %q not found", *class)
	}
	path := found.GoFile
	if path == "" {
		path = filepath.Join("internal", "sites", snake(*class)+".go")
	}
	if _, err := os.Stat(path); err == nil && !*force {
		return fmt.Errorf("%s already exists (use --force)", path)
	}
	if !filepath.IsLocal(path) {
		return fmt.Errorf("scaffold path %q is not local", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "package sites\n\n")
	fmt.Fprintf(&b, "// %s ports recipe_scrapers.%s.\n", found.PythonClass, found.PythonClass)
	fmt.Fprintf(&b, "// Hosts: %s\n", strings.Join(found.Hosts, ", "))
	fmt.Fprintf(&b, "// Implemented fields: %s\n", strings.Join(found.ImplementedFields, ", "))
	fmt.Fprintf(&b, "var %s = &Scraper{\n", scraperVar(found.PythonClass))
	fmt.Fprintf(&b, "\tFields: map[string]FieldFunc{\n")
	for _, field := range found.ImplementedFields {
		if field == "host" {
			continue
		}
		fmt.Fprintf(&b, "\t\t%q: func(ctx *Context) (any, bool, error) {\n", field)
		fmt.Fprintf(&b, "\t\t\t_ = ctx\n")
		fmt.Fprintf(&b, "\t\t\treturn nil, false, nil\n")
		fmt.Fprintf(&b, "\t\t},\n")
	}
	fmt.Fprintf(&b, "\t},\n")
	fmt.Fprintf(&b, "}\n")
	return writeFile(path, []byte(b.String()))
}

func load(dir string) ([]aggregateSite, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read fragments: %w", err)
	}
	hosts := map[string]string{}
	classes := map[string]bool{}
	var sites []aggregateSite
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var f fragment
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&f); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if f.PythonClass == "" {
			return nil, fmt.Errorf("%s: missing python_class", path)
		}
		if f.PythonModule == "" {
			return nil, fmt.Errorf("%s: missing python_module", path)
		}
		if len(f.Hosts) == 0 {
			return nil, fmt.Errorf("%s: missing hosts", path)
		}
		if classes[f.PythonClass] {
			return nil, fmt.Errorf("%s: duplicate python_class %q", path, f.PythonClass)
		}
		classes[f.PythonClass] = true
		for _, host := range f.Hosts {
			if prev, ok := hosts[host]; ok {
				return nil, fmt.Errorf("%s: host %q already used by %s", path, host, prev)
			}
			hosts[host] = f.PythonClass
		}
		implemented := append([]string(nil), f.ImplementedFields...)
		implemented = append(implemented, f.Overrides...)
		sites = append(sites, aggregateSite{
			PythonClass:       f.PythonClass,
			PythonModule:      f.PythonModule,
			Hosts:             append([]string(nil), f.Hosts...),
			Fixtures:          append([]string(nil), f.Fixtures...),
			ImplementedFields: implemented,
			SchemaMode:        f.SchemaMode,
			CanonicalHost:     f.CanonicalHost,
			SkipBestImage:     f.SkipBestImage,
			GoFile:            f.GoFile,
		})
	}
	if len(sites) == 0 {
		return nil, fmt.Errorf("no site fragments found in %s", dir)
	}
	sort.Slice(sites, func(i, j int) bool { return sites[i].PythonClass < sites[j].PythonClass })
	return sites, nil
}

func writeRegistry(path string, sites []aggregateSite) error {
	if !filepath.IsLocal(path) {
		return fmt.Errorf("scaffold path %q is not local", path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("// Code generated by scrapergen. DO NOT EDIT.\n\npackage sites\n\n")
	b.WriteString("// registry maps each accepted host to its site metadata. It is immutable after init.\n")
	b.WriteString("var registry = map[string]Site{\n")
	for _, site := range sites {
		for _, host := range site.Hosts {
			fmt.Fprintf(&b, "\t%q: {\n", host)
			fmt.Fprintf(&b, "\t\tPythonClass: %q,\n", site.PythonClass)
			fmt.Fprintf(&b, "\t\tPythonModule: %q,\n", site.PythonModule)
			fmt.Fprintf(&b, "\t\tHosts: %s,\n", goStrings(site.Hosts))
			fmt.Fprintf(&b, "\t\tFixtures: %s,\n", goStrings(site.Fixtures))
			fmt.Fprintf(&b, "\t\tImplemented: %s,\n", goStrings(site.ImplementedFields))
			fmt.Fprintf(&b, "\t\tSchemaMode: %q,\n", site.SchemaMode)
			fmt.Fprintf(&b, "\t\tCanonicalHost: %q,\n", site.CanonicalHost)
			if site.SkipBestImage {
				fmt.Fprintf(&b, "\t\tSkipBestImage: true,\n")
			}
			fmt.Fprintf(&b, "\t\tGoFile: %q,\n", site.GoFile)
			if site.GoFile != "" {
				fmt.Fprintf(&b, "\t\tScraper: %s,\n", scraperVar(site.PythonClass))
			}
			b.WriteString("\t},\n")
		}
	}
	b.WriteString("}\n")
	formatted, err := format.Source([]byte(b.String()))
	if err != nil {
		return fmt.Errorf("format registry: %w", err)
	}
	return writeFile(path, formatted)
}

func writeAggregate(path string, sites []aggregateSite) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(aggregate{Sites: sites}, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return writeFile(path, data)
}

func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".scrapergen-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

func goStrings(values []string) string {
	if len(values) == 0 {
		return "nil"
	}
	var b strings.Builder
	b.WriteString("[]string{")
	for i, value := range values {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%q", value)
	}
	b.WriteString("}")
	return b.String()
}

func scraperVar(class string) string {
	if class == "" {
		return "siteScraper"
	}
	return strings.ToLower(class[:1]) + class[1:] + "Scraper"
}

var nonSnake = regexp.MustCompile(`([a-z0-9])([A-Z])`)

func snake(value string) string {
	value = nonSnake.ReplaceAllString(value, `${1}_${2}`)
	return strings.ToLower(value)
}
