package config

import "testing"

func mk(name, email string) *Account {
	return &Account{F: map[string]string{"name": name, "email": email}}
}

func TestMatch(t *testing.T) {
	accs := []*Account{
		mk("cumulus13", "cumulus13@gmail.com"),
		mk("licface13", "licface13@gmail.com"),
		mk("todutplay", "todutplay@gmail.com"),
	}
	cases := []struct {
		pat  string
		want int
	}{
		{"cum*", 1},
		{"*13", 2},
		{"gmail", 3},
		{"licface13", 1},
		{"LICFACE13", 1},
		{"nope", 0},
		{"*", 3},
		{"", 3},
	}
	for _, c := range cases {
		if got := len(Match(c.pat, accs)); got != c.want {
			t.Errorf("Match(%q) = %d accounts, want %d", c.pat, got, c.want)
		}
	}
}

func TestMasked(t *testing.T) {
	if !IsMasked("*****") || IsMasked("abcd") || IsMasked("") {
		t.Error("IsMasked misbehaves")
	}
	if got := MaskSecret("abcd"); got != "••••" {
		t.Errorf("MaskSecret = %q", got)
	}
}

func TestSplitList(t *testing.T) {
	got := SplitList(`C:\a.toml,D:\b.toml;E:\c.toml`)
	if len(got) != 3 || got[1] != `D:\b.toml` {
		t.Errorf("SplitList = %q", got)
	}
}
