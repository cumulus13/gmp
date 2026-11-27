// Package config handles gmp's own settings file, resolution of which
// gmtui config files to read, and the account model.
package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cumulus13/gmp/internal/tomlite"
)

// DefaultClearAfter is the default clipboard auto-clear delay in seconds.
const DefaultClearAfter = 30

// Settings is the content of ~/.gmp/config.toml.
type Settings struct {
	Files      []string // gmtui config files (wildcards and ~ allowed)
	ClearAfter int      // seconds; 0 disables auto-clear
}

// HomeDir returns the user's home directory, or "." if unknown.
func HomeDir() string {
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return "."
}

// SettingsPath is the location of gmp's own settings file.
func SettingsPath() string { return filepath.Join(HomeDir(), ".gmp", "config.toml") }

// DefaultGmtui is the conventional gmtui config location.
func DefaultGmtui() string { return filepath.Join(HomeDir(), ".gmtui", "config.toml") }

// Exists reports whether p exists.
func Exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// LoadSettings reads the settings file; a missing or broken file yields defaults.
func LoadSettings() Settings {
	s := Settings{ClearAfter: DefaultClearAfter}
	secs, err := tomlite.ParseFile(SettingsPath())
	if err != nil || len(secs) == 0 {
		return s
	}
	for _, l := range secs[0].Lines {
		if l.Kind != tomlite.KindKV {
			continue
		}
		switch l.Key {
		case "files", "file":
			if l.IsArray {
				s.Files = append(s.Files, l.Items...)
			} else if l.Val != "" {
				s.Files = append(s.Files, l.Val)
			}
		case "clear_after", "clear":
			if n, err := strconv.Atoi(l.Val); err == nil && n >= 0 {
				s.ClearAfter = n
			}
		}
	}
	return s
}

// SaveSettings writes the settings file (creating ~/.gmp if needed).
func SaveSettings(s Settings) error {
	sp := SettingsPath()
	if err := os.MkdirAll(filepath.Dir(sp), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("# gmp configuration\n#\n")
	b.WriteString("# files = gmtui config files to read. Multiple files, wildcards (*.toml) and ~ are supported.\n")
	b.WriteString("files = [\n")
	for _, f := range s.Files {
		b.WriteString("  " + tomlite.Quote(f) + ",\n")
	}
	b.WriteString("]\n\n# Clear the clipboard automatically after N seconds (0 = disabled)\n")
	b.WriteString("clear_after = " + strconv.Itoa(s.ClearAfter) + "\n")
	return os.WriteFile(sp, []byte(b.String()), 0o600)
}

// SplitList splits a comma/semicolon separated list of paths.
func SplitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' })
}

// ExpandPath expands ~ and wildcards. A pattern with no matches is returned
// unchanged so the caller can report it as missing.
func ExpandPath(p string) []string {
	p = strings.TrimSpace(p)
	if p == "" {
		return nil
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		p = filepath.Join(HomeDir(), p[1:])
	}
	if strings.ContainsAny(p, "*?[") {
		if m, err := filepath.Glob(p); err == nil && len(m) > 0 {
			return m
		}
	}
	return []string{filepath.Clean(p)}
}

// NormalizeStored makes a path suitable for storing in the settings file:
// absolute, unless it uses ~ or wildcards.
func NormalizeStored(p string) string {
	if strings.HasPrefix(p, "~") || strings.ContainsAny(p, "*?[") {
		return p
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// ResolveFiles decides which gmtui config files to use and reports where the
// decision came from. Priority: flagFiles (--config) > $GMP_CONFIG >
// settings file > ~/.gmtui/config.toml.
func ResolveFiles(flagFiles []string) ([]string, string) {
	var raw []string
	src := ""
	if len(flagFiles) > 0 {
		raw, src = flagFiles, "--config"
	} else if e := os.Getenv("GMP_CONFIG"); e != "" {
		raw, src = SplitList(e), "$GMP_CONFIG"
	} else if s := LoadSettings(); len(s.Files) > 0 {
		raw, src = s.Files, "settings"
	} else {
		raw, src = []string{DefaultGmtui()}, "default"
	}
	seen := map[string]bool{}
	var out []string
	for _, r := range raw {
		for _, p := range ExpandPath(r) {
			key := strings.ToLower(p)
			if !seen[key] {
				seen[key] = true
				out = append(out, p)
			}
		}
	}
	return out, src
}
