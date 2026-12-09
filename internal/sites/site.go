package sites

// Site is the metadata for one upstream scraper class. The registry maps every
// accepted host to its Site.
type Site struct {
	PythonClass   string
	PythonModule  string
	Hosts         []string
	Fixtures      []string
	Implemented   []string
	SchemaMode    string
	CanonicalHost string
	SkipBestImage bool
	GoFile        string
	Scraper       *Scraper
}

// Lookup returns the metadata for a normalized host.
func Lookup(host string) (Site, bool) {
	site, ok := Registry[host]
	return site, ok
}
