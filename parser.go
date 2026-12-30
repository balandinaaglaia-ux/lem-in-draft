package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// maxAnts guards against absurd inputs that would print forever.
const maxAnts = 10_000_000

// Farm is the validated description of a colony.
type Farm struct {
	Ants       int
	Rooms      []string // room names, indexed by room id
	Links      [][2]int // tunnels as pairs of room ids
	Start, End int
}

type parser struct {
	farm    Farm
	ids     map[string]int
	linked  map[[2]int]bool
	pending string // "##start" or "##end" still waiting for its room
}

// Parse validates the file content and builds a Farm.
func Parse(content string) (*Farm, error) {
	p := &parser{
		farm:   Farm{Start: -1, End: -1},
		ids:    map[string]int{},
		linked: map[[2]int]bool{},
	}
	for i, line := range strings.Split(content, "\n") {
		if err := p.line(strings.TrimSpace(line)); err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
	}
	switch {
	case p.farm.Ants == 0:
		return nil, errors.New("invalid number of ants")
	case p.pending != "":
		return nil, fmt.Errorf("no room after %s", p.pending)
	case p.farm.Start < 0:
		return nil, errors.New("no start room found")
	case p.farm.End < 0:
		return nil, errors.New("no end room found")
	}
	return &p.farm, nil
}

func (p *parser) line(line string) error {
	switch {
	case line == "##start" || line == "##end":
		return p.command(line)
	case strings.HasPrefix(line, "#"): // comments and unknown commands
		return nil
	case line == "":
		return errors.New("empty line")
	case p.farm.Ants == 0:
		n, err := strconv.Atoi(line)
		if err != nil || n <= 0 || n > maxAnts {
			return errors.New("invalid number of ants")
		}
		p.farm.Ants = n
		return nil
	}
	fields := strings.Fields(line)
	switch len(fields) {
	case 3:
		return p.room(fields)
	case 1:
		return p.link(line)
	}
	return errors.New("unrecognised line")
}

func (p *parser) command(cmd string) error {
	already := (cmd == "##start" && p.farm.Start >= 0) || (cmd == "##end" && p.farm.End >= 0)
	if p.farm.Ants == 0 || p.pending != "" || already {
		return fmt.Errorf("unexpected %s", cmd)
	}
	p.pending = cmd
	return nil
}

func (p *parser) room(f []string) error {
	name := f[0]
	if len(p.farm.Links) > 0 {
		return errors.New("room defined after links")
	}
	if strings.HasPrefix(name, "L") {
		return errors.New("room name cannot start with L")
	}
	if _, ok := p.ids[name]; ok {
		return fmt.Errorf("duplicated room %q", name)
	}
	for _, c := range f[1:] {
		if _, err := strconv.Atoi(c); err != nil {
			return fmt.Errorf("invalid coordinates for room %q", name)
		}
	}
	id := len(p.farm.Rooms)
	p.ids[name] = id
	p.farm.Rooms = append(p.farm.Rooms, name)

	switch p.pending {
	case "##start":
		p.farm.Start = id
	case "##end":
		p.farm.End = id
	}
	p.pending = ""
	return nil
}

func (p *parser) link(line string) error {
	if p.pending != "" {
		return fmt.Errorf("no room after %s", p.pending)
	}
	// Room names may contain '-', so try every possible split point.
	a, b, matches := 0, 0, 0
	for i := range line {
		if line[i] != '-' {
			continue
		}
		x, okX := p.ids[line[:i]]
		y, okY := p.ids[line[i+1:]]
		if okX && okY {
			a, b = x, y
			matches++
		}
	}
	if matches != 1 {
		return fmt.Errorf("invalid link or unknown room in %q", line)
	}
	if a == b {
		return fmt.Errorf("room linked to itself in %q", line)
	}
	key := [2]int{min(a, b), max(a, b)}
	if p.linked[key] {
		return fmt.Errorf("duplicated link %q", line)
	}
	p.linked[key] = true
	p.farm.Links = append(p.farm.Links, [2]int{a, b})
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
