package main

import (
	"errors"
	"math"
	"sort"
)

// Each room is split into an "in" and an "out" node joined by an edge of
// capacity 1, so that no two paths can share a room.
func inNode(room int) int  { return 2 * room }
func outNode(room int) int { return 2*room + 1 }

type edge struct {
	to, rev   int // rev is the index of the opposite edge in graph[to]
	cap, cost int
	original  bool
}

type graph [][]edge

func (g graph) addEdge(from, to, cost int) {
	g[from] = append(g[from], edge{to: to, rev: len(g[to]), cap: 1, cost: cost, original: true})
	g[to] = append(g[to], edge{to: from, rev: len(g[from]) - 1, cost: -cost})
}

func buildGraph(f *Farm) graph {
	g := make(graph, 2*len(f.Rooms))
	for r := range f.Rooms {
		g.addEdge(inNode(r), outNode(r), 0)
	}
	for _, l := range f.Links {
		g.addEdge(outNode(l[0]), inNode(l[1]), 1)
		g.addEdge(outNode(l[1]), inNode(l[0]), 1)
	}
	return g
}

// augment pushes one unit of flow along the cheapest residual path (SPFA,
// which copes with the negative costs of reverse edges). It reports false
// when the sink cannot be reached.
func (g graph) augment(source, sink int) bool {
	dist := make([]int, len(g))
	for i := range dist {
		dist[i] = math.MaxInt
	}
	prevNode := make([]int, len(g))
	prevEdge := make([]int, len(g))
	queued := make([]bool, len(g))
	dist[source] = 0
	queue := []int{source}

	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		queued[u] = false
		for i, e := range g[u] {
			if e.cap == 0 || dist[u]+e.cost >= dist[e.to] {
				continue
			}
			dist[e.to] = dist[u] + e.cost
			prevNode[e.to], prevEdge[e.to] = u, i
			if !queued[e.to] {
				queued[e.to] = true
				queue = append(queue, e.to)
			}
		}
	}
	if dist[sink] == math.MaxInt {
		return false
	}
	for v := sink; v != source; v = prevNode[v] {
		e := &g[prevNode[v]][prevEdge[v]]
		e.cap--
		g[v][e.rev].cap++
	}
	return true
}

// paths follows the flow from start to end. Each path lists the rooms an
// ant enters, so its length is the number of turns needed to walk it.
func (g graph) paths(f *Farm) [][]int {
	used := func(room int) (next []int) {
		for _, e := range g[outNode(room)] {
			if e.original && e.cap == 0 {
				next = append(next, e.to/2)
			}
		}
		return next
	}
	var result [][]int
	for _, room := range used(f.Start) {
		path := []int{room}
		for room != f.End {
			room = used(room)[0]
			path = append(path, room)
		}
		result = append(result, path)
	}
	sort.Slice(result, func(i, j int) bool { return len(result[i]) < len(result[j]) })
	return result
}

// turnsNeeded returns the smallest T such that all ants arrive within T
// turns. A path of length l delivers T-l+1 ants in T turns.
func turnsNeeded(paths [][]int, ants int) int {
	return sort.Search(ants+len(paths[0]), func(t int) bool {
		delivered := 0
		for _, p := range paths {
			delivered += max(0, t-len(p)+1)
		}
		return delivered >= ants
	})
}

// Solve returns the set of room-disjoint paths that moves every ant in the
// fewest turns. After k augmentations the flow is the k disjoint paths of
// minimal total length; we keep whichever k finishes soonest.
func Solve(f *Farm) ([][]int, int, error) {
	g := buildGraph(f)
	var best [][]int
	bestTurns := math.MaxInt

	for k := 0; k < f.Ants && g.augment(outNode(f.Start), inNode(f.End)); k++ {
		paths := g.paths(f)
		if t := turnsNeeded(paths, f.Ants); t < bestTurns {
			best, bestTurns = paths, t
		}
	}
	if best == nil {
		return nil, 0, errors.New("no path between start and end")
	}
	return best, bestTurns, nil
}
