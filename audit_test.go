package main

import (
	"os"
	"strings"
	"testing"
)

func load(t *testing.T, name string) (*Farm, error) {
	t.Helper()
	data, err := os.ReadFile("examples/" + name + ".txt")
	if err != nil {
		t.Fatal(err)
	}
	return Parse(strings.TrimRight(string(data), "\n"))
}

func TestAuditTurnLimits(t *testing.T) {
	limits := map[string]int{
		"example00": 6, "example01": 8, "example02": 11,
		"example03": 6, "example04": 6, "example05": 8,
	}
	for name, limit := range limits {
		farm, err := load(t, name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		_, turns, err := Solve(farm)
		if err != nil || turns > limit {
			t.Errorf("%s: %d turns (limit %d), error: %v", name, turns, limit, err)
		}
	}
}

func TestAuditBadExamples(t *testing.T) {
	for _, name := range []string{"badexample00", "badexample01"} {
		if _, err := load(t, name); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
