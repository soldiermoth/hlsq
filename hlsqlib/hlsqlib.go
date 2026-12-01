package hlsqlib

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	intRe   = regexp.MustCompile(`^\d+$`)
	floatRe = regexp.MustCompile(`^\d+\.\d+$`)
)

// ParseAttr take a key & value string to convert to a tuple
func ParseAttr(k, v string) Attr {
	attr := Attr{Key: k}
	switch {
	default:
		attr.Value = AttrEnum(v)
	case v == "":
		return attr
	case intRe.MatchString(v):
		i, _ := strconv.Atoi(v)
		attr.Value = AttrInt(i)
	case floatRe.MatchString(v):
		f, _ := strconv.ParseFloat(v, 64)
		attr.Value = AttrFloat(f)
	case strings.EqualFold(v, "YES") || strings.EqualFold(v, "NO"):
		attr.Value = AttrBool(strings.EqualFold(v, "YES"))
	case len(v) >= 2 && v[0] == '"' && v[len(v)-1] == '"':
		attr.Value = AttrString(v[1 : len(v)-1])
	}
	return attr
}

type runeBuffer struct{ runes []rune }

func (b runeBuffer) peek() rune {
	if len(b.runes) > 0 {
		return b.runes[0]
	}
	return '\n'
}

func (b *runeBuffer) takeUntil(t rune) string {
	var escaped bool
	for i, r := range b.runes {
		if r == t && !escaped {
			out := b.runes[:i]
			b.runes = b.runes[i+1:]
			return string(out)
		}
		escaped = r == '\\'
	}
	out := string(b.runes)
	b.runes = nil
	return out
}
func (b *runeBuffer) pop() (rune, bool) {
	if len(b.runes) == 0 {
		return '0', false
	}
	out := b.runes[0]
	b.runes = b.runes[1:]
	return out, true
}

// Scanner reads through an M3U8 file & parses it into Tags
type Scanner struct {
	last          bool
	err           error
	current, next Tag
	buf           *bufio.Scanner
}

// NewScanner creates a new scanner from a Reader
func NewScanner(r io.Reader) *Scanner {
	s := &Scanner{buf: bufio.NewScanner(r)}
	// Read once to get ball rolling
	s.Scan()
	return s
}

// Tag returns the current tag after a Scan()
func (s Scanner) Tag() Tag { return s.current }

// Scan advances the scanner to the next Tag
func (s *Scanner) Scan() bool {
	for s.buf.Scan() {
		// Get to next Tag
		line := s.buf.Text()
		if !strings.HasPrefix(line, "#") {
			s.next.Trailing = append(s.next.Trailing, Raw(line))
			continue
		}
		s.current = s.next
		s.next, s.err = ParseTag(line)
		return true
	}
	if !s.last {
		s.last = true
		s.current = s.next
		return true
	}
	return false
}

// Tags returns an iterator over the remaining tags, for use with range:
//
//	for tag := range scanner.Tags() { ... }
func (s *Scanner) Tags() iter.Seq[Tag] {
	return func(yield func(Tag) bool) {
		for s.Scan() {
			if !yield(s.Tag()) {
				return
			}
		}
	}
}

// ParseTag reads one line & parses it into the right structure
func ParseTag(s string) (Tag, error) {
	parts := strings.SplitN(s, ":", 2)
	tag := Tag{Name: parts[0]}
	if len(parts) == 1 {
		return tag, nil
	}
	buf := runeBuffer{runes: []rune(parts[1])}
	for key := buf.takeUntil('='); key != ""; key = buf.takeUntil('=') {
		var v string
		if buf.peek() == '"' {
			buf.pop()
			v = "\"" + buf.takeUntil('"') + "\""
		}
		v += buf.takeUntil(',')
		tag.Attrs = append(tag.Attrs, ParseAttr(key, v))
	}
	return tag, nil
}

// SerializeOption is a function that is applied during serialization
type SerializeOption func(*Tag) bool

// Chomp is an option that removes whitespace
var Chomp = SerializeOption(func(t *Tag) bool {
	var newRaw []Raw
	for _, raw := range t.Trailing {
		if strings.TrimSpace(string(raw)) == "" {
			continue
		}
		newRaw = append(newRaw, raw)
	}
	t.Trailing = newRaw
	return true
})

// ColorLines returns a SerializeOption to color the output
func ColorLines(settings ColorSettings, tags ...SpecificTagColors) SerializeOption {
	var (
		tag  = NewColorizer(settings.Tag)
		attr = NewColorizer(settings.Attr)
		raw  = Colorizer("")
	)
	if settings.Raw > 0 {
		raw = NewColorizer(settings.Raw)
	}
	return SerializeOption(func(t *Tag) bool {
		tagColor := tag
		for _, override := range tags {
			if o, ok := override(t.Name); ok {
				tagColor = o
			}
		}
		t.Name = tagColor.S(t.Name)
		for i, a := range t.Attrs {
			t.Attrs[i].Key = attr.S(a.Key)
		}
		for i, r := range t.Trailing {
			t.Trailing[i] = Raw(raw.S(string(r)))
		}
		return true
	})
}

// AttrMatch is a matcher func that will filter tags that have an attribute that satisfies the function
func AttrMatch(f func(Attr) bool) SerializeOption {
	return SerializeOption(func(t *Tag) bool {
		return slices.ContainsFunc(t.Attrs, f)
	})
}

// Serialize writes one line to the output
func Serialize(o io.Writer, line Tag, opts ...SerializeOption) {
	var ok bool
	for _, opt := range opts {
		if ok = opt(&line); !ok {
			return
		}
	}
	var out strings.Builder
	out.WriteString(line.Name)
	if len(line.Attrs) > 0 {
		out.WriteByte(':')
	}
	for i, attr := range line.Attrs {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(attr.Key)
		if attr.Value != nil {
			out.WriteByte('=')
			out.WriteString(attr.Value.String())
		}
	}
	fmt.Fprintln(o, out.String())
	for _, raw := range line.Trailing {
		fmt.Fprintln(o, string(raw))
	}
}
