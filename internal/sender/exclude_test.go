package sender

import (
	"encoding/binary"
	"testing"
)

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

// The rules arrive by the wire as rsync sends them (length + "- pattern"):
// one with a wildcard must be accepted and applied, not refused.
func TestRecvFilterListWildcard(t *testing.T) {
	var wire []byte
	for _, r := range []string{"- NTUSER.DAT*", "- /pagefile.sys", "- *.tmp"} {
		wire = binary.LittleEndian.AppendUint32(wire, uint32(len(r)))
		wire = append(wire, r...)
	}
	wire = binary.LittleEndian.AppendUint32(wire, 0)
	st := fuzzTransfer(t, wire)
	l, err := RecvFilterList(st.Conn)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{
		"Users/a/NTUSER.DAT":           true,
		"Users/a/NTUSER.DAT{x}.TM.blf": true,
		"pagefile.sys":                 true,
		"sub/pagefile.sys":             false,
		"a/b.tmp":                      true,
		"a/b.txt":                      false,
	} {
		if got := l.matches(name, false); got != want {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
}
