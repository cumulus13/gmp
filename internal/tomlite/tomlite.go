// Package tomlite is a deliberately forgiving, line-oriented parser for the
// small TOML subset used by gmtui and gmp config files.
//
// Unlike a strict TOML parser it never fails on bad input: lines it cannot
// understand (for example stray ANSI leftovers such as `8;5;231m`) are kept
// as KindJunk, and bare values (`password = ****`) are accepted as-is.
package tomlite

import (
	"os"
	"strings"
)

// Line kinds.
const (
	KindBlank   = "blank"
	KindComment = "comment"
	KindSection = "section"
	KindKV      = "kv"
	KindJunk    = "junk"
)

// Line is a single parsed (logical) line.
type Line struct {
	N       int    // 1-based line number
	Kind    string // one of the Kind* constants
	Raw     string // original text
	Key     string // key, or section name for KindSection
	Val     string // parsed value (unquoted)
	Quoted  bool   // the value was a quoted string
	IsArray bool   // the value is an array
	Items   []string
	Array   bool // KindSection only: [[name]] instead of [name]
	rawVal  string
}

// Section is a table: the implicit top-level one (Name == "") or a [name] / [[name]].
type Section struct {
	Name  string
	Array bool
	File  string
	At    int // line number of the header (0 for the top-level section)
	Lines []Line
}

func validKey(k string) bool {
	if k == "" {
		return false
	}
	for _, r := range k {
		if !(r == '_' || r == '-' || r == '.' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')) {
			return false
		}
	}
	return true
}

// parseString parses a quoted string at the start of s and returns the value
// and the remainder. Double-quoted strings are lenient: unknown escapes such
// as the `\U` in "C:\Users" are kept verbatim.
func parseString(s string) (string, string, bool) {
	if s == "" {
		return "", "", false
	}
	if s[0] == '\'' {
		i := strings.IndexByte(s[1:], '\'')
		if i < 0 {
			return "", "", false
		}
		return s[1 : 1+i], s[2+i:], true
	}
	var b strings.Builder
	for i := 1; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\':
			if i+1 >= len(s) {
				return "", "", false
			}
			i++
			switch s[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case '"':
				b.WriteByte('"')
			case '\\':
				b.WriteByte('\\')
			default:
				b.WriteByte('\\')
				b.WriteByte(s[i])
			}
		case '"':
			return b.String(), s[i+1:], true
		default:
			b.WriteByte(c)
		}
	}
	return "", "", false
}

// parseArray extracts the string items of an array that starts at s[0] == '['.
// The boolean reports whether the closing ']' was seen.
func parseArray(s string) ([]string, bool) {
	var out []string
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '"', '\'':
			v, rest, ok := parseString(s[i:])
			if !ok {
				return out, false
			}
			out = append(out, v)
			i = len(s) - len(rest) - 1
		case '#':
			j := strings.IndexByte(s[i:], '\n')
			if j < 0 {
				return out, false
			}
			i += j
		case ']':
			return out, true
		}
	}
	return out, false
}

func parseLine(raw string, n int) Line {
	t := strings.TrimSpace(raw)
	switch {
	case t == "":
		return Line{N: n, Kind: KindBlank, Raw: raw}
	case strings.HasPrefix(t, "#"):
		return Line{N: n, Kind: KindComment, Raw: raw}
	case strings.HasPrefix(t, "["):
		end := strings.Index(t, "]")
		if end < 0 {
			return Line{N: n, Kind: KindJunk, Raw: raw}
		}
		return Line{
			N: n, Kind: KindSection, Raw: raw,
			Key:   strings.Trim(t[:end], "[ \t"),
			Array: strings.HasPrefix(t, "[["),
		}
	}
	eq := strings.Index(t, "=")
	if eq <= 0 {
		return Line{N: n, Kind: KindJunk, Raw: raw}
	}
	key := strings.TrimSpace(t[:eq])
	if !validKey(key) {
		return Line{N: n, Kind: KindJunk, Raw: raw}
	}
	val := strings.TrimSpace(t[eq+1:])
	l := Line{N: n, Kind: KindKV, Raw: raw, Key: key}
	switch {
	case val == "":
	case val[0] == '"' || val[0] == '\'':
		v, _, ok := parseString(val)
		if !ok {
			l.Kind = KindJunk
			return l
		}
		l.Val, l.Quoted = v, true
	case val[0] == '[':
		l.IsArray, l.rawVal = true, val
	default:
		for _, sep := range []string{" #", "\t#"} {
			if i := strings.Index(val, sep); i >= 0 {
				val = val[:i]
			}
		}
		l.Val = strings.TrimSpace(val)
	}
	return l
}

// Parse parses text. fname is only recorded in the returned sections.
// The first returned section is always the implicit top-level one.
func Parse(text, fname string) []*Section {
	text = strings.TrimPrefix(text, "\ufeff")
	text = strings.ReplaceAll(text, "\r\n", "\n")
	raw := strings.Split(text, "\n")
	cur := &Section{File: fname}
	secs := []*Section{cur}
	for i := 0; i < len(raw); i++ {
		l := parseLine(raw[i], i+1)
		if l.Kind == KindSection {
			cur = &Section{Name: l.Key, Array: l.Array, File: fname, At: i + 1}
			secs = append(secs, cur)
			continue
		}
		if l.Kind == KindKV && l.IsArray {
			buf := l.rawVal
			for {
				items, closed := parseArray(buf)
				if closed || i+1 >= len(raw) {
					l.Items = items
					break
				}
				i++
				buf += "\n" + raw[i]
				l.Raw += "\n" + raw[i]
			}
		}
		cur.Lines = append(cur.Lines, l)
	}
	return secs
}

// ParseFile reads and parses the file at fname.
func ParseFile(fname string) ([]*Section, error) {
	data, err := os.ReadFile(fname)
	if err != nil {
		return nil, err
	}
	return Parse(string(data), fname), nil
}

// Quote renders s as a TOML string, preferring a literal ('...') string so
// Windows paths need no escaping.
func Quote(s string) string {
	if !strings.Contains(s, "'") {
		return "'" + s + "'"
	}
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

// CommentKey returns the key of a commented-out assignment ("# key = value"),
// or "" if the comment is not an assignment.
func CommentKey(t string) string {
	t = strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(t), "# \t"))
	i := strings.Index(t, "=")
	if i <= 0 {
		return ""
	}
	return strings.TrimSpace(t[:i])
}
