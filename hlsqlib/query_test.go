package hlsqlib

import "testing"

func TestParseQuery(t *testing.T) {
	attrs := []Attr{
		{"BANDWIDTH", AttrInt(2523597)},
		{"FRAME-RATE", AttrFloat(29.97)},
		{"TYPE", AttrEnum("AUDIO")},
		{"NAME", AttrString("English")},
		{"DEFAULT", AttrBool(true)},
	}
	for _, tc := range []struct {
		query string
		want  []string // keys of the attrs that match
	}{
		{"bandwidth > 2000000", []string{"BANDWIDTH"}},
		{"bandwidth >= 2523597", []string{"BANDWIDTH"}},
		{"bandwidth < 2000000", nil},
		{"bandwidth <= 2523597", []string{"BANDWIDTH"}},
		{"bandwidth = 2523597", []string{"BANDWIDTH"}},
		{"bandwidth != 2523597", nil},
		{"frame-rate > 29.5", []string{"FRAME-RATE"}},
		{"type = audio", []string{"TYPE"}},
		{"type != video", []string{"TYPE"}},
		{`name ~ "eng"`, []string{"NAME"}},
		{`name !~ "eng"`, nil},
		{`name rlike "^En"`, []string{"NAME"}},
		{"default = yes", []string{"DEFAULT"}},
		{"default = no", nil},
		// A numeric query never matches a string attribute.
		{"name > 1", nil},
	} {
		t.Run(tc.query, func(t *testing.T) {
			q, err := ParseQuery(tc.query)
			if err != nil {
				t.Fatalf("could not parse %q: %v", tc.query, err)
			}
			var got []string
			for _, a := range attrs {
				if q(a) {
					got = append(got, a.Key)
				}
			}
			if len(got) != len(tc.want) || (len(got) == 1 && got[0] != tc.want[0]) {
				t.Errorf("expected matches %v got %v", tc.want, got)
			}
		})
	}
}

func TestParseQueryErrors(t *testing.T) {
	for _, q := range []string{
		"bandwidth",
		"bandwidth > 1 2",
		"bandwidth ~ 100",
		`name > "x"`,
		"name = ",
	} {
		t.Run(q, func(t *testing.T) {
			if _, err := ParseQuery(q); err == nil {
				t.Errorf("expected an error for %q", q)
			}
		})
	}
}

func TestParseQueryRlike(t *testing.T) {
	if _, err := ParseQuery(`name rlike "("`); err == nil {
		t.Error("expected an invalid rlike pattern to return an error")
	}
}
