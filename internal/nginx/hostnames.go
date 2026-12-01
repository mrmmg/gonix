package nginx

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// maxIncludeDepth bounds how far nested include directives are followed.
const maxIncludeDepth = 6

// SitesEnabledPatterns returns the file name patterns (e.g. "*", "*.conf",
// "*.service") with which nginx loads files from sitesEnabled, found by
// reading the main configuration file and every file it includes. found is
// false when no include points at sitesEnabled; err is set when the main file
// cannot be read (callers then change nothing).
func SitesEnabledPatterns(configDir, configFile, sitesEnabled string) (patterns []string, found bool, err error) {
	if configFile == "" {
		configFile = filepath.Join(configDir, "nginx.conf")
	}
	if _, err := os.ReadFile(configFile); err != nil {
		return nil, false, err
	}
	want := filepath.Clean(sitesEnabled)
	seen := map[string]bool{}
	var walk func(file string, depth int)
	walk = func(file string, depth int) {
		if depth > maxIncludeDepth || seen[file] {
			return
		}
		seen[file] = true
		data, err := os.ReadFile(file)
		if err != nil {
			return
		}
		for _, m := range reInclude.FindAllStringSubmatch(stripComments(string(data)), -1) {
			pattern := strings.Trim(strings.TrimSpace(m[1]), `"'`)
			if !filepath.IsAbs(pattern) {
				pattern = filepath.Join(configDir, pattern)
			}
			if filepath.Clean(filepath.Dir(pattern)) == want {
				p := filepath.Base(pattern)
				if !contains(patterns, p) {
					patterns = append(patterns, p)
				}
				found = true
				continue
			}
			matches, _ := filepath.Glob(pattern)
			for _, f := range matches {
				walk(f, depth+1)
			}
		}
	}
	walk(configFile, 0)
	return patterns, found, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// LoadedBy reports whether a file called name in sites-enabled is loaded by
// at least one of patterns.
func LoadedBy(patterns []string, name string) bool {
	for _, p := range patterns {
		if ok, _ := filepath.Match(p, name); ok {
			return true
		}
	}
	return false
}

// suffixOf returns the fixed ending of a "*<suffix>" pattern ("" for "*").
// ok is false for patterns a file name cannot be built from, like "site-*".
func suffixOf(pattern string) (string, bool) {
	rest, ok := strings.CutPrefix(pattern, "*")
	if !ok || strings.ContainsAny(rest, "*?[") {
		return "", false
	}
	return rest, true
}

// HostNaming says how new host files must be named for nginx to load them.
type HostNaming struct {
	Patterns []string // what nginx loads from sites-enabled
	Known    bool     // an include for sites-enabled was found
	Suffix   string   // appended to the domain for new files
	// Unbuildable is set when nginx only loads patterns a name cannot be
	// built from (like "site-*") and no override is configured.
	Unbuildable bool
}

// Name returns the file name for a host with the given domain.
func (n HostNaming) Name(domain string) string { return domain + n.Suffix }

// Loaded reports whether nginx would load a sites-enabled entry called name.
// It is true when the naming is unknown, so nothing is flagged by mistake.
func (n HostNaming) Loaded(name string) bool {
	return !n.Known || LoadedBy(n.Patterns, name)
}

// ResolveNaming works out the naming from the patterns nginx loads, unless
// override is set, which is used as the suffix as is.
func ResolveNaming(configDir, configFile, sitesEnabled, override string) HostNaming {
	pats, found, err := SitesEnabledPatterns(configDir, configFile, sitesEnabled)
	n := HostNaming{Patterns: pats, Known: err == nil && found}
	if override != "" {
		n.Suffix = override
		return n
	}
	if !n.Known {
		return n
	}
	if contains(pats, "*") {
		return n // everything is loaded, no suffix needed
	}
	for _, p := range pats {
		if s, ok := suffixOf(p); ok {
			n.Suffix = s
			return n
		}
	}
	n.Unbuildable = true
	return n
}

// Misnamed returns the listed hosts whose file nginx does not load from
// sites-enabled because its name matches none of the include patterns.
func (n HostNaming) Misnamed(list []ListedHost) []ListedHost {
	var out []ListedHost
	for _, h := range list {
		if !n.Loaded(h.FileName) {
			out = append(out, h)
		}
	}
	return out
}

// Explain says, in one sentence, why file is not loaded.
func (n HostNaming) Explain(file string) string {
	return "nginx.conf loads only " + strings.Join(n.Patterns, ", ") + " from sites-enabled, and " + file + " matches none of them, so nginx ignores it"
}

// Rename moves a host's sites-available file to newName and, when it was
// enabled, re-points its sites-enabled symlink. It refuses to overwrite.
func (m *Manager) Rename(oldName, newName string) error {
	from, to := filepath.Join(m.SitesAvailable, oldName), filepath.Join(m.SitesAvailable, newName)
	if _, err := os.Lstat(to); err == nil {
		return fmt.Errorf("%s already exists", to)
	}
	wasEnabled := m.IsEnabled(oldName)
	if err := os.Rename(from, to); err != nil {
		return err
	}
	if wasEnabled {
		_ = m.Disable(oldName)
		return m.Enable(newName)
	}
	return nil
}

// Suffixes lists every ending a new host file may have so that nginx loads
// it: one per "*<suffix>" pattern, the preferred one first. A bare "*" gives
// the empty suffix (shown as "no extension" by callers).
func (n HostNaming) Suffixes() []string {
	var out []string
	if n.Suffix != "" || n.Known {
		out = append(out, n.Suffix)
	}
	for _, p := range n.Patterns {
		if s, ok := suffixOf(p); ok && !contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

// ValidSuffix checks that a file called domain+suffix would be loaded.
func (n HostNaming) ValidSuffix(suffix string) error {
	if suffix != "" && !strings.HasPrefix(suffix, ".") {
		return fmt.Errorf("a file extension starts with a dot, like .conf")
	}
	if n.Known && !LoadedBy(n.Patterns, "x"+suffix) {
		return fmt.Errorf("nginx.conf does not load files ending in %q from sites-enabled (it loads %s)", suffix, strings.Join(n.Patterns, ", "))
	}
	return nil
}

// SuffixLabel is how a suffix is shown to a person.
func SuffixLabel(suffix string) string {
	if suffix == "" {
		return "(no extension)"
	}
	return suffix
}

// SuffixFromLabel is the reverse of SuffixLabel.
func SuffixFromLabel(label string) string {
	if label == SuffixLabel("") {
		return ""
	}
	return label
}
