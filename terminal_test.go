package main

import (
	"strings"
	"testing"
)

func TestResources(t *testing.T) {
	c := light("Test")
	if !c.valid() || c.Ram != 3 || c.View != 6 || c.Sim != 4 || c.Players != 4 {
		t.Fatal("light defaults")
	}
	for _, tc := range []struct {
		battery bool
		free    uint64
		ok      bool
	}{{true, 16 << 30, false}, {false, (5 << 30) - 1, false}, {false, 5 << 30, true}, {false, 8 << 30, true}} {
		if (resources(c, tc.battery, tc.free) == nil) != tc.ok {
			t.Errorf("unexpected check %+v", tc)
		}
	}
}
func TestLogSize(t *testing.T) {
	lines = nil
	logline(strings.Repeat("a", 10000))
	if len(lines[0]) > 1030 {
		t.Fatal("oversize log")
	}
	for i := 0; i < 110; i++ {
		logline("ok")
	}
	if len(lines) > 100 {
		t.Fatal("unbounded logs")
	}
}
