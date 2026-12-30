package main

import (
	"bytes"
	"strings"
	"testing"
)

const simple = "3\n##start\n0 1 0\n##end\n1 5 0\n2 9 0\n3 13 0\n0-2\n2-3\n3-1"

func TestSimple(t *testing.T) {
	farm, err := Parse(simple)
	if err != nil {
		t.Fatal(err)
	}
	paths, turns, err := Solve(farm)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	Simulate(&out, farm, paths, turns)
	want := "L1-2\nL1-3 L2-2\nL1-1 L2-3 L3-2\nL2-1 L3-3\nL3-1\n"
	if out.String() != want {
		t.Errorf("got:\n%swant:\n%s", out.String(), want)
	}
}

// The single shortest path blocks two disjoint ones; the solver must undo it.
func TestShortestPathTrap(t *testing.T) {
	input := "10\n##start\ns 0 0\na 1 0\nb 2 0\nc 1 1\nd 2 1\n##end\ne 3 0\n" +
		"s-a\na-b\nb-e\ns-c\nc-b\na-d\nd-e"
	farm, err := Parse(input)
	if err != nil {
		t.Fatal(err)
	}
	paths, turns, err := Solve(farm)
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || turns != 7 {
		t.Errorf("got %d paths and %d turns, want 2 and 7", len(paths), turns)
	}
}

func TestInvalid(t *testing.T) {
	cases := map[string]string{
		"zero ants":      strings.Replace(simple, "3\n", "0\n", 1),
		"no start":       strings.Replace(simple, "##start\n", "", 1),
		"no end":         strings.Replace(simple, "##end\n", "", 1),
		"duplicate room": strings.Replace(simple, "2 9 0", "1 9 0", 1),
		"unknown room":   simple + "\n3-9",
		"self link":      simple + "\n2-2",
		"duplicate link": simple + "\n2-0",
		"bad coordinate": strings.Replace(simple, "2 9 0", "2 x 0", 1),
		"empty file":     "",
	}
	for name, input := range cases {
		if _, err := Parse(input); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestNoPath(t *testing.T) {
	farm, err := Parse(strings.Replace(simple, "\n2-3", "", 1))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Solve(farm); err == nil {
		t.Error("expected a no-path error")
	}
}
