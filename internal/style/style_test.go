// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Devill

package style

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	cases := []struct {
		in   string
		want RGB
		bad  bool
	}{
		{"#22d3ee", RGB{0x22, 0xd3, 0xee}, false},
		{"22d3ee", RGB{0x22, 0xd3, 0xee}, false},
		{"#abc", RGB{0xaa, 0xbb, 0xcc}, false},
		{"255,0,16", RGB{255, 0, 16}, false},
		{"cyan", RGB{0x22, 0xd3, 0xee}, false},
		{"auto", RGB{}, true},
		{"", RGB{}, true},
		{"not-a-colour", RGB{}, true},
		{"#12", RGB{}, true},
		{"300,0,0", RGB{}, true},
		{"ansi:196", RGB{255, 0, 0}, false},
		{"ansi:999", RGB{}, true},
	}
	for _, tc := range cases {
		got, err := Parse(tc.in)
		if tc.bad {
			if err == nil {
				t.Errorf("Parse(%q) = %v, want error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("Parse(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("Parse(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestPaintDepths(t *testing.T) {
	c := RGB{10, 20, 30}
	cases := map[int]string{
		DepthTrue: "\x1b[38;2;10;20;30mX\x1b[0m",
		Depth256:  "\x1b[38;5;",
		Depth16:   "\x1b[",
	}
	for depth, want := range cases {
		th := Theme{Enabled: true, Depth: depth}
		got := th.Paint("X", Style{FG: c, HasFG: true})
		if !strings.HasPrefix(got, want) {
			t.Errorf("depth %d: Paint = %q, want prefix %q", depth, got, want)
		}
	}
	off := Theme{Enabled: false}
	if got := off.Paint("X", Style{FG: c, HasFG: true}); got != "X" {
		t.Errorf("disabled theme painted %q", got)
	}
}

func TestTo256Range(t *testing.T) {
	for r := 0; r < 256; r += 17 {
		c := RGB{uint8(r), uint8(255 - r), uint8(r / 2)}
		n := To256(c)
		if n < 16 || n > 255 {
			t.Fatalf("To256(%v) = %d out of range", c, n)
		}
	}
	if got := To256(RGB{255, 255, 255}); got != 231 {
		t.Errorf("white maps to %d, want 231", got)
	}
	if got := To256(RGB{0, 0, 0}); got != 16 {
		t.Errorf("black maps to %d, want 16", got)
	}
}

func TestMixAndNames(t *testing.T) {
	a, b := RGB{0, 0, 0}, RGB{255, 255, 255}
	if got := Mix(a, b, 0.5); got != (RGB{128, 128, 128}) {
		t.Errorf("Mix midpoint = %v", got)
	}
	names := Names()
	if len(names) < 20 {
		t.Fatalf("only %d colour names", len(names))
	}
	for i := 1; i < len(names); i++ {
		if names[i-1] > names[i] {
			t.Fatalf("Names not sorted: %q before %q", names[i-1], names[i])
		}
	}
}
