package hlsqlib

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	numOps = map[string]func(float64, AttrValue) bool{
		">":  numOp(func(f, t float64) bool { return f > t }),
		">=": numOp(func(f, t float64) bool { return f >= t }),
		"<":  numOp(func(f, t float64) bool { return f < t }),
		"<=": numOp(func(f, t float64) bool { return f <= t }),
		"=":  numOp(func(f, t float64) bool { return f == t }),
		"!=": numOp(func(f, t float64) bool { return f != t }),
	}
	strOps = map[string]func(string, AttrValue) bool{
		"=":  func(t string, a AttrValue) bool { s, ok := attrAsString(a); return ok && strings.EqualFold(s, t) },
		"!=": func(t string, a AttrValue) bool { s, ok := attrAsString(a); return ok && !strings.EqualFold(s, t) },
		"~": func(t string, a AttrValue) bool {
			t = strings.ToLower(t)
			s, ok := attrAsString(a)
			s = strings.ToLower(s)
			return ok && strings.Contains(s, t)
		},
		"!~": func(t string, a AttrValue) bool {
			t = strings.ToLower(t)
			s, ok := attrAsString(a)
			s = strings.ToLower(s)
			return ok && !strings.Contains(s, t)
		},
	}
)

// numOp adapts a float comparison into an operator that first checks the
// attribute holds a number.
func numOp(cmp func(f, t float64) bool) func(float64, AttrValue) bool {
	return func(t float64, a AttrValue) bool {
		f, ok := attrAsNum(a)
		return ok && cmp(f, t)
	}
}

func attrAsNum(t AttrValue) (float64, bool) {
	switch n := t.(type) {
	case AttrInt:
		return float64(n), true
	case AttrFloat:
		return float64(n), true
	}
	return 0, false
}

func attrAsString(t AttrValue) (string, bool) {
	switch s := t.(type) {
	case AttrString:
		return string(s), true
	case AttrEnum:
		return string(s), true
	case AttrBool:
		return s.String(), true
	}
	return "", false
}

// Query is a function that returns true when matched against an attribute
type Query func(Attr) bool

// ParseQuery takes a string in form of {attr} {op} {value} & turns it into a Query func
func ParseQuery(q string) (Query, error) {
	q = strings.TrimSpace(q)
	pieces := strings.Split(q, " ")
	if len(pieces) != 3 {
		return nil, fmt.Errorf("expected '{name} {op} {value}' got %q", q)
	}
	var (
		match func(AttrValue) bool
		t     = ParseAttr(pieces[0], pieces[2])
		op    = pieces[1]
	)
	if n, ok := attrAsNum(t.Value); ok {
		if opFunc, ok := numOps[op]; ok {
			match = func(a AttrValue) bool { return opFunc(n, a) }
		}
	} else if str, ok := attrAsString(t.Value); ok {
		if opFunc, ok := strOps[op]; ok {
			match = func(a AttrValue) bool { return opFunc(str, a) }
		}
	}
	if op == "rlike" {
		// Compile once up front so a bad pattern is an error rather than a panic on every attribute.
		pattern := pieces[2]
		if s, ok := t.Value.(AttrString); ok {
			pattern = string(s)
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("invalid rlike pattern %q: %w", pattern, err)
		}
		match = func(a AttrValue) bool { s, ok := attrAsString(a); return ok && re.MatchString(s) }
	}
	if match == nil {
		return nil, fmt.Errorf("no operator %q defined on type %T", op, t.Value)
	}
	return Query(func(a Attr) bool {
		return strings.EqualFold(a.Key, t.Key) && match(a.Value)
	}), nil
}
