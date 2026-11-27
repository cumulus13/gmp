package config

import (
	"fmt"
	"os"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/cumulus13/gmp/internal/tomlite"
	"github.com/cumulus13/gmp/internal/ui"
)

// Account is one [[accounts]] section of a gmtui config file.
type Account struct {
	Sec  *tomlite.Section
	File string
	F    map[string]string // key -> value of the active (uncommented) assignments
}

// Label is the name shown for the account.
func (a *Account) Label() string {
	if n := a.F["name"]; n != "" {
		return n
	}
	if e := a.F["email"]; e != "" {
		return e
	}
	return "(unnamed)"
}

// Col is the account's configured color, or cyan if missing/invalid.
func (a *Account) Col() string {
	if c := a.F["color"]; c != "" {
		if _, _, _, ok := ui.HexRGB(c); ok {
			return c
		}
	}
	return "#00FFFF"
}

// LoadAccounts reads every [[accounts]] section from files. Unreadable files
// are reported in the returned error slice; the rest are still loaded.
func LoadAccounts(files []string) ([]*Account, []error) {
	var out []*Account
	var errs []error
	for _, f := range files {
		secs, err := tomlite.ParseFile(f)
		if err != nil {
			if os.IsNotExist(err) {
				err = fmt.Errorf("file not found")
			}
			errs = append(errs, fmt.Errorf("cannot read %s: %v", f, err))
			continue
		}
		for _, s := range secs {
			if s.Name != "accounts" {
				continue
			}
			a := &Account{Sec: s, File: f, F: map[string]string{}}
			for _, l := range s.Lines {
				if l.Kind == tomlite.KindKV && !l.IsArray {
					if _, dup := a.F[l.Key]; !dup {
						a.F[l.Key] = l.Val
					}
				}
			}
			out = append(out, a)
		}
	}
	return out, errs
}

// CountAccounts returns the number of [[accounts]] sections in f.
func CountAccounts(f string) int {
	secs, err := tomlite.ParseFile(f)
	if err != nil {
		return 0
	}
	n := 0
	for _, s := range secs {
		if s.Name == "accounts" {
			n++
		}
	}
	return n
}

// Match returns the accounts selected by pat.
//
// pat is compared (case-insensitively) with the account name, the e-mail
// address and the e-mail local part. A pattern with wildcards (* ? [) is a
// glob; otherwise it is a substring match. Exact matches win over partial ones.
func Match(pat string, accs []*Account) []*Account {
	p := strings.ToLower(strings.TrimSpace(pat))
	if p == "" || p == "*" {
		return accs
	}
	wild := strings.ContainsAny(p, "*?[")
	var exact, res []*Account
	for _, a := range accs {
		name := strings.ToLower(a.F["name"])
		email := strings.ToLower(a.F["email"])
		local := email
		if i := strings.IndexByte(email, '@'); i > 0 {
			local = email[:i]
		}
		hit, isExact := false, false
		for _, c := range []string{name, email, local} {
			if c == "" {
				continue
			}
			if wild {
				if ok, _ := path.Match(p, c); ok {
					hit = true
				}
				continue
			}
			if c == p {
				isExact = true
			}
			if strings.Contains(c, p) {
				hit = true
			}
		}
		if isExact {
			exact = append(exact, a)
		}
		if hit || isExact {
			res = append(res, a)
		}
	}
	if len(exact) > 0 {
		return exact
	}
	return res
}

// IsMasked reports whether s consists only of mask characters (* or •),
// i.e. the real secret was hidden by whatever produced the file.
func IsMasked(s string) bool { return s != "" && strings.Trim(s, "*•") == "" }

// MaskSecret hides s behind bullets (already-masked values are returned as is).
func MaskSecret(s string) string {
	if IsMasked(s) {
		return s
	}
	return strings.Repeat("•", utf8.RuneCountInString(s))
}
