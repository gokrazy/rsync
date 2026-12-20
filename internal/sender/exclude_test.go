package sender

import "testing"

func TestFilterMatches(t *testing.T) {
	l := &filterRuleList{}
	for _, r := range []string{"+ /keep/x.tmp", "- /largas", "- *.tmp", "- cache/", "- var/session", "- **/node_modules/**", "- /a?c"} {
		fr, err := parseFilter(r)
		if err != nil {
			t.Fatal(err)
		}
		l.addRule(fr)
	}
	for _, c := range []struct {
		name string
		dir  bool
		excl bool
	}{
		{"largas", true, true},      // anchored to the root
		{"sub/largas", true, false}, // anchored: not in subdirectories
		{"x.tmp", false, true},      // wildcard without slash: last component
		{"d/e/x.tmp", false, true},
		{"keep/x.tmp", false, false}, // first matching rule wins (+)
		{"cache", true, true},        // directories only
		{"cache", false, false},
		{"w/cache", true, true},
		{"var/session", true, true}, // with slash: full path or trailing part
		{"www/var/session", true, true},
		{"www/xvar/session", true, false},
		{"p/node_modules/q/r.js", false, true}, // ** crosses slashes
		{"abc", false, true},
		{"a/c", false, false}, // ? does not cross slashes
		{"datos/x.txt", false, false},
	} {
		if got := l.matches(c.name, c.dir); got != c.excl {
			t.Errorf("%q (dir=%v): excluded=%v, want %v", c.name, c.dir, got, c.excl)
		}
	}
}
