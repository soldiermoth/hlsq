package hlsqlib_test

import (
	"testing"

	"github.com/soldiermoth/hlsq/hlsqlib"
)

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
