// Command visualizer turns the output of lem-in (read from standard input)
// into visualizer.html, a 3D animation of the ants.
package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

//go:embed page.html
var page string

type Room struct {
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type Move struct {
	Ant  int `json:"ant"`
	Room int `json:"room"`
}

type Colony struct {
	Ants  int      `json:"ants"`
	Start int      `json:"start"`
	End   int      `json:"end"`
	Rooms []Room   `json:"rooms"`
	Links [][2]int `json:"links"`
	Turns [][]Move `json:"turns"`
}

func parse(r io.Reader) (*Colony, error) {
	c := &Colony{Start: -1, End: -1}
	ids := map[string]int{}
	pending := ""
	inMoves := false
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 64*1024*1024) // move lines can be long

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		fields := strings.Fields(line)
		switch {
		case strings.HasPrefix(line, "ERROR"):
			return nil, errors.New(line)
		case line == "":
			inMoves = true
		case inMoves:
			var turn []Move
			for _, f := range fields {
				parts := strings.SplitN(strings.TrimPrefix(f, "L"), "-", 2)
				if len(parts) != 2 {
					return nil, fmt.Errorf("bad move %q", f)
				}
				ant, err := strconv.Atoi(parts[0])
				room, ok := ids[parts[1]]
				if err != nil || !ok || ant < 1 || ant > c.Ants {
					return nil, fmt.Errorf("bad move %q", f)
				}
				turn = append(turn, Move{ant, room})
			}
			c.Turns = append(c.Turns, turn)
		case line == "##start" || line == "##end":
			pending = line
		case strings.HasPrefix(line, "#"):
		case c.Ants == 0:
			c.Ants, _ = strconv.Atoi(line)
		case len(fields) == 3:
			x, _ := strconv.Atoi(fields[1])
			y, _ := strconv.Atoi(fields[2])
			ids[fields[0]] = len(c.Rooms)
			if pending == "##start" {
				c.Start = len(c.Rooms)
			} else if pending == "##end" {
				c.End = len(c.Rooms)
			}
			pending = ""
			c.Rooms = append(c.Rooms, Room{fields[0], float64(x), float64(y)})
		default:
			for i := range line {
				if line[i] != '-' {
					continue
				}
				a, okA := ids[line[:i]]
				b, okB := ids[line[i+1:]]
				if okA && okB {
					c.Links = append(c.Links, [2]int{a, b})
				}
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if c.Ants <= 0 || c.Start < 0 || c.End < 0 || len(c.Turns) == 0 {
		return nil, errors.New("input is not lem-in output")
	}
	return c, nil
}

func main() {
	colony, err := parse(os.Stdin)
	if err != nil {
		fmt.Println("visualizer:", err)
		os.Exit(1)
	}
	data, err := json.Marshal(colony) // escapes <, > and &
	if err != nil {
		fmt.Println("visualizer:", err)
		os.Exit(1)
	}
	html := strings.Replace(page, "/*DATA*/null", string(data), 1)
	if err := os.WriteFile("visualizer.html", []byte(html), 0o644); err != nil {
		fmt.Println("visualizer:", err)
		os.Exit(1)
	}
	fmt.Println("Created visualizer.html - open it in your browser.")
}
