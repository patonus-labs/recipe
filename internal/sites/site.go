package sites

// Site is the metadata for one upstream scraper class. The registry maps every
// accepted host to its Site.
type Site struct {
	// PythonClass is the upstream class name this site ports.
	PythonClass string
	// PythonModule is the upstream module name.
	PythonModule string
	// Hosts lists the accepted hosts for this site.
	Hosts []string
	// Fixtures lists upstream fixture paths used by the eval.
	Fixtures []string
	// Implemented lists the field names the site scraper handles.
	Implemented []string
	// SchemaMode selects a site-specific schema.org interpretation.
	SchemaMode string
	// CanonicalHost overrides the reported host when non-empty.
	CanonicalHost string
	// SkipBestImage disables best-image selection for this site.
	SkipBestImage bool
	// GoFile is the source file for the site scraper, if any.
	GoFile string
	// Scraper holds the site field functions, or nil for a schema-only site.
	Scraper *Scraper
}

// Lookup returns the metadata for a normalized host. The returned Site and its
// slices are read-only and must not be mutated.
func Lookup(host string) (Site, bool) {
	site, ok := registry[host]
	return site, ok
}

// Hosts returns the registered hosts. The caller owns the returned slice.
func Hosts() []string {
	out := make([]string, 0, len(registry))
	for host := range registry {
		out = append(out, host)
	}
	return out
}

// RegisterForTest adds a temporary registry entry. It is intended only for
// tests in packages that cannot construct a private registry.
func RegisterForTest(host string, site Site) {
	registry[host] = site
}

// UnregisterForTest removes an entry added by RegisterForTest.
func UnregisterForTest(host string) {
	delete(registry, host)
}
