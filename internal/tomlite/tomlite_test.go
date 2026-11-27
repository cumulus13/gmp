package tomlite

import "testing"

const sample = `poll_interval = 60

[[accounts]]
email = "a@gmail.com"
# password = "aaaa bbbb cccc dddd"
password = *********
8;5;231m
smtp_port = 587
color = "#00FFFF" # inline comment

[[accounts]]
name = 'b'
`

func TestParseLenient(t *testing.T) {
	secs := Parse(sample, "x.toml")
	if len(secs) != 3 {
		t.Fatalf("got %d sections, want 3", len(secs))
	}
	acc := secs[1]
	if acc.Name != "accounts" || !acc.Array {
		t.Fatalf("unexpected section header: %+v", acc)
	}
	junk := 0
	vals := map[string]string{}
	for _, l := range acc.Lines {
		switch l.Kind {
		case KindJunk:
			junk++
		case KindKV:
			vals[l.Key] = l.Val
		}
	}
	if junk != 1 {
		t.Errorf("junk lines = %d, want 1", junk)
	}
	want := map[string]string{
		"email":     "a@gmail.com",
		"password":  "*********",
		"smtp_port": "587",
		"color":     "#00FFFF",
	}
	for k, v := range want {
		if vals[k] != v {
			t.Errorf("%s = %q, want %q", k, vals[k], v)
		}
	}
}

func TestMultiLineArray(t *testing.T) {
	text := "files = [\n  'C:\\a\\b.toml', # comment\n  \"D:\\x\\y.toml\",\n]\nclear_after = 30\n"
	secs := Parse(text, "s")
	var items []string
	clear := ""
	for _, l := range secs[0].Lines {
		if l.Kind != KindKV {
			continue
		}
		switch l.Key {
		case "files":
			items = l.Items
		case "clear_after":
			clear = l.Val
		}
	}
	if len(items) != 2 || items[0] != `C:\a\b.toml` || items[1] != `D:\x\y.toml` {
		t.Errorf("items = %q", items)
	}
	if clear != "30" {
		t.Errorf("clear_after = %q, want 30", clear)
	}
}

func TestQuote(t *testing.T) {
	if got := Quote(`C:\a`); got != `'C:\a'` {
		t.Errorf("Quote literal = %s", got)
	}
	if got := Quote(`it's`); got != `"it's"` {
		t.Errorf("Quote double = %s", got)
	}
}

func TestCommentKey(t *testing.T) {
	if got := CommentKey(`  # password = "x"`); got != "password" {
		t.Errorf("CommentKey = %q", got)
	}
	if got := CommentKey("# just a note"); got != "" {
		t.Errorf("CommentKey = %q, want empty", got)
	}
}
