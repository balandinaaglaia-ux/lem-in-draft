package main

import (
	"fmt"
	"io"
)

type ant struct {
	id, path, step int
}

// quotas says how many ants take each path.
func quotas(paths [][]int, ants, turns int) []int {
	q := make([]int, len(paths))
	total := 0
	for i, p := range paths {
		q[i] = max(0, turns-len(p)+1)
		total += q[i]
	}
	// Remove the surplus from the longest paths first.
	for i := len(q) - 1; i >= 0 && total > ants; i-- {
		if q[i] > 0 {
			q[i]--
			total--
		}
	}
	return q
}

// Simulate writes one line of moves per turn.
func Simulate(w io.Writer, f *Farm, paths [][]int, turns int) {
	waiting := quotas(paths, f.Ants, turns)
	var moving []ant // always ordered by ant id
	nextID := 1

	for turn := 0; turn < turns; turn++ {
		for i := range paths {
			if waiting[i] > 0 {
				moving = append(moving, ant{id: nextID, path: i})
				waiting[i]--
				nextID++
			}
		}
		still := moving[:0]
		for i, a := range moving {
			if i > 0 {
				fmt.Fprint(w, " ")
			}
			fmt.Fprintf(w, "L%d-%s", a.id, f.Rooms[paths[a.path][a.step]])
			a.step++
			if a.step < len(paths[a.path]) {
				still = append(still, a)
			}
		}
		moving = still
		fmt.Fprintln(w)
	}
}
