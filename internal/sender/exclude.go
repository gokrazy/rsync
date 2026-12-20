package sender

import (
	"fmt"
	"io"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/gokrazy/rsync/internal/rsyncwire"
)

type filterRuleList struct {
	Filters []*filterRule
}

// exclude.c:add_rule
func (l *filterRuleList) addRule(fr *filterRule) {
	if strings.HasSuffix(fr.pattern, "/") {
		fr.flag |= filtruleDirectory
		fr.pattern = strings.TrimSuffix(fr.pattern, "/")
	}
	if strings.ContainsFunc(fr.pattern, func(r rune) bool {
		return r == '*' || r == '[' || r == '?'
	}) {
		fr.flag |= filtruleWild
	}
	l.Filters = append(l.Filters, fr)
}

// exclude.c:check_filter
// matches reports whether name (relative to the transfer root) is excluded.
// Like tridge rsync, the first matching rule wins: "-" excludes, "+" includes.
func (l *filterRuleList) matches(name string, isDir bool) bool {
	name = filepath.ToSlash(name)
	for _, fr := range l.Filters {
		if fr.matches(name, isDir) {
			return fr.flag&filtruleInclude == 0
		}
	}
	return false
}

// exclude.c:recv_filter_list
func RecvFilterList(c *rsyncwire.Conn) (*filterRuleList, error) {
	var l filterRuleList
	const exclusionListEnd = 0
	const bigpathbuflen = 4096 + 1024 // matches rsync.h
	for {
		length, err := c.ReadInt32()
		if err != nil {
			return nil, err
		}
		if length == exclusionListEnd {
			break
		}
		if length < 0 || length >= bigpathbuflen {
			return nil, fmt.Errorf("overflow: filter rule length=%d", length)
		}
		line := make([]byte, length)
		if _, err := io.ReadFull(c.Reader, line); err != nil {
			return nil, err
		}
		fr, err := parseFilter(string(line))
		if err != nil {
			return nil, err
		}
		l.addRule(fr)
		if fr.flag&filtruleWild != 0 {
			return nil, fmt.Errorf("wildcard filter rules not yet implemented")
		}
	}
	return &l, nil
}

const (
	filtruleInclude = 1 << iota
	filtruleClearList
	filtruleDirectory
	filtruleWild
)

type filterRule struct {
	flag    int
	pattern string
}

// exclude.c:rule_matches
// matches follows the pattern rules of tridge rsync (exclude.c): a leading
// "/" anchors the pattern to the transfer root; a trailing "/" (already turned
// into filtruleDirectory) only matches directories; a pattern without "/" is
// matched against the last path component, one with "/" against the full path
// or any trailing part of it that starts at a component boundary. Wildcards:
// "*" and "?" (not crossing "/"), "[...]" and "**" (crossing "/").
func (fr *filterRule) matches(name string, isDir bool) bool {
	if fr.flag&filtruleDirectory != 0 && !isDir {
		return false
	}
	p := fr.pattern
	anchored := strings.HasPrefix(p, "/")
	p = strings.TrimPrefix(p, "/")
	switch {
	case anchored:
		return wildMatch(p, name)
	case !strings.Contains(p, "/"):
		return wildMatch(p, path.Base(name))
	}
	for s := name; ; {
		if wildMatch(p, s) {
			return true
		}
		i := strings.IndexByte(s, '/')
		if i < 0 {
			return false
		}
		s = s[i+1:]
	}
}

func wildMatch(pattern, name string) bool {
	if !strings.ContainsAny(pattern, "*?[") {
		return pattern == name
	}
	if !strings.Contains(pattern, "**") {
		ok, err := path.Match(pattern, name)
		return err == nil && ok
	}
	re, err := globRegexp(pattern)
	return err == nil && re.MatchString(name)
}

// globRegexp translates a pattern containing "**" into a regular expression.
func globRegexp(p string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(p); i++ {
		switch c := p[i]; c {
		case '*':
			if i+1 < len(p) && p[i+1] == '*' {
				b.WriteString(".*")
				i++
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		case '[':
			k := strings.IndexByte(p[i:], ']')
			if k < 0 {
				b.WriteString(`\[`)
				continue
			}
			b.WriteString(p[i : i+k+1])
			i += k
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

// exclude.c:parse_filter_str / exclude.c:parse_rule_tok
func parseFilter(line string) (*filterRule, error) {
	rule := new(filterRule)

	// We only support what rsync calls XFLG_OLD_PREFIXES
	if strings.HasPrefix(line, "- ") {
		// clear include flag
		rule.flag &= ^filtruleInclude
		line = strings.TrimPrefix(line, "- ")
	} else if strings.HasPrefix(line, "+ ") {
		// set include flag
		rule.flag |= filtruleInclude
		line = strings.TrimPrefix(line, "+ ")
	} else if strings.HasPrefix(line, "!") {
		// set clear_list flag
		rule.flag |= filtruleClearList
	}

	rule.pattern = line

	return rule, nil
}
