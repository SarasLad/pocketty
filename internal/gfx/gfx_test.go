package gfx

import (
	"strings"
	"testing"
)

func TestHex(t *testing.T) {
	if got := Hex("#ff8000"); got != (Color{255, 128, 0}) {
		t.Errorf("Hex(#ff8000) = %v", got)
	}
	if got := Hex("nope"); got != (Color{}) {
		t.Errorf("Hex(nope) = %v, want black", got)
	}
}

func TestMix(t *testing.T) {
	got := Mix(Color{0, 0, 0}, Color{255, 255, 255}, 0.5)
	if got != (Color{128, 128, 128}) {
		t.Errorf("Mix = %v, want 128 grey", got)
	}
}

func TestNewRoundsHeightToEven(t *testing.T) {
	if c := New(3, 5); c.H != 6 {
		t.Errorf("H = %d, want 6", c.H)
	}
}

func TestSetIgnoresOutOfRange(t *testing.T) {
	c := New(4, 4)
	c.Set(-1, 0, Color{1, 1, 1})
	c.Set(4, 0, Color{1, 1, 1})
	c.Set(0, 4, Color{1, 1, 1})
	c.Set(3, 3, Color{9, 9, 9})
	if c.At(3, 3) != (Color{9, 9, 9}) {
		t.Error("an in-range pixel should be set")
	}
}

func TestLineReachesBothEnds(t *testing.T) {
	c := New(8, 8)
	red := Color{255, 0, 0}
	c.Line(1, 1, 6, 4, red)
	if c.At(1, 1) != red || c.At(6, 4) != red {
		t.Error("a line should include both end points")
	}
}

func TestStringShape(t *testing.T) {
	c := New(5, 6)
	lines := strings.Split(c.String(), "\n")
	if len(lines) != 3 {
		t.Fatalf("lines = %d, want 3", len(lines))
	}
	for _, l := range lines {
		if n := strings.Count(l, "▀"); n != 5 {
			t.Errorf("blocks per line = %d, want 5", n)
		}
	}
}
