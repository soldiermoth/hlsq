package hlsqlib_test

import (
	"testing"

	"github.com/soldiermoth/hlsq/hlsqlib"
)

func TestParseColor(t *testing.T) {
	for in, want := range map[string]hlsqlib.Color{
		"red":        hlsqlib.Red,
		"Light-Blue": hlsqlib.LightBlue,
		"WHITE":      hlsqlib.White,
	} {
		t.Run(in, func(t *testing.T) {
			got, err := hlsqlib.ParseColor(in)
			if err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			if got != want {
				t.Errorf("expected %d got %d", want, got)
			}
		})
	}
	if _, err := hlsqlib.ParseColor("chartreuse"); err == nil {
		t.Error("expected an error for an unknown color")
	}
}

func BenchmarkColor_S(b *testing.B) {
	var (
		in     = "hello world"
		result string
		red    = hlsqlib.NewColorizer(hlsqlib.Red)
	)
	for b.Loop() {
		result = red.S(in)
	}
	if result == "" {
		b.Fatal("Should be non-empty")
	}
}

func BenchmarkColor_B(b *testing.B) {
	var (
		in     = []byte("hello world")
		result []byte
		red    = hlsqlib.NewColorizer(hlsqlib.Red)
	)
	for b.Loop() {
		result = red.B(in)
	}
	if len(result) == 0 {
		b.Fatal("Should be non-empty")
	}
}
