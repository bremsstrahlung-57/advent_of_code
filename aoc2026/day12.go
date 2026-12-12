package main

import (
	"container/heap"
	"fmt"
	"strings"
)

func runDay12(lines []string) {
	fmt.Printf("Part 1: %d\n", day12Part1(lines))
	fmt.Printf("Part 2: %d\n", day12Part2(lines))
}

type room12 struct {
	recursive, mundane []string
}

func parseRooms12(lines []string) map[byte]room12 {
	rooms := map[byte]room12{}
	for i := 0; i < len(lines); {
		line := strings.TrimSpace(lines[i])
		if !strings.HasPrefix(line, "Room \"") {
			i++
			continue
		}
		name := line[6]
		i++
		var rows []string
		for i < len(lines) {
			line = strings.TrimSpace(lines[i])
			if strings.HasPrefix(line, "Room \"") {
				break
			}
			if line != "" {
				rows = append(rows, line)
			}
			i++
		}
		n := len(rows) / 2
		rooms[name] = room12{rows[:n], rows[n:]}
	}
	return rooms
}

const (
	up12 = iota
	right12
	down12
	left12
)

type edge12 struct {
	to   int
	cost int64
}

type graph12 struct {
	adj [][]edge12

	doors [4]map[int]int
	size  int
}

func newGraph12(size int) *graph12 {
	g := &graph12{size: size}
	for i := range g.doors {
		g.doors[i] = map[int]int{}
	}
	return g
}

func (g *graph12) node() int {
	g.adj = append(g.adj, nil)
	return len(g.adj) - 1
}

func (g *graph12) connect(a, b int, cost int64) {
	if a == b {
		return
	}

	for i, e := range g.adj[a] {
		if e.to != b {
			continue
		}
		if cost < e.cost {
			g.adj[a][i].cost = cost
			for j, back := range g.adj[b] {
				if back.to == a {
					g.adj[b][j].cost = cost
					break
				}
			}
		}
		return
	}
	g.adj[a] = append(g.adj[a], edge12{b, cost})
	g.adj[b] = append(g.adj[b], edge12{a, cost})
}

func mundane12(rows []string) *graph12 {
	n := len(rows)
	g := newGraph12(n)
	ids := make([][]int, n)
	for r := 0; r < n; r++ {
		ids[r] = make([]int, n)
		for c := 0; c < n; c++ {
			ids[r][c] = -1
			if rows[r][c] != '.' {
				continue
			}
			v := g.node()
			ids[r][c] = v
			if r == 0 {
				g.doors[up12][c] = v
			}
			if r == n-1 {
				g.doors[down12][c] = v
			}
			if c == 0 {
				g.doors[left12][r] = v
			}
			if c == n-1 {
				g.doors[right12][r] = v
			}

			if r > 0 && ids[r-1][c] >= 0 {
				g.connect(v, ids[r-1][c], 1)
			}
			if c > 0 && ids[r][c-1] >= 0 {
				g.connect(v, ids[r][c-1], 1)
			}
		}
	}
	return compress12(g)
}

func compress12(g *graph12) *graph12 {
	n := len(g.adj)
	boundary := make([]int, n)
	for _, side := range g.doors {
		for _, v := range side {
			boundary[v]++
		}
	}

	degree := make([]int, n)
	dead := make([]bool, n)
	queue := make([]int, 0)
	for v, es := range g.adj {
		degree[v] = len(es)
		if (degree[v] == 0 && boundary[v] < 2) || (boundary[v] == 0 && degree[v] == 1) {
			dead[v] = true
			queue = append(queue, v)
		}
	}
	for head := 0; head < len(queue); head++ {
		v := queue[head]
		for _, e := range g.adj[v] {
			u := e.to
			if dead[u] {
				continue
			}
			degree[u]--
			if (degree[u] == 0 && boundary[u] < 2) || (boundary[u] == 0 && degree[u] == 1) {
				dead[u] = true
				queue = append(queue, u)
			}
		}
	}

	seen := make([]bool, n)
	for v := range g.adj {
		if dead[v] || seen[v] {
			continue
		}
		queue = queue[:0]
		queue = append(queue, v)
		seen[v] = true
		count := 0
		for head := 0; head < len(queue); head++ {
			u := queue[head]
			count += boundary[u]
			for _, e := range g.adj[u] {
				if !dead[e.to] && !seen[e.to] {
					seen[e.to] = true
					queue = append(queue, e.to)
				}
			}
		}
		if count < 2 {
			for _, u := range queue {
				dead[u] = true
			}
		}
	}

	result := newGraph12(g.size)
	ids := make([]int, n)
	for v := range ids {
		ids[v] = -1
		if !dead[v] && (boundary[v] > 0 || degree[v] != 2) {
			ids[v] = result.node()
		}
	}
	for side, doors := range g.doors {
		for offset, v := range doors {
			if ids[v] >= 0 {
				result.doors[side][offset] = ids[v]
			}
		}
	}

	for v, id := range ids {
		if id < 0 {
			continue
		}
		for _, e := range g.adj[v] {
			if dead[e.to] {
				continue
			}
			prev, cur, cost := v, e.to, e.cost
			for ids[cur] < 0 {

				for _, next := range g.adj[cur] {
					if !dead[next.to] && next.to != prev {
						prev, cur, cost = cur, next.to, cost+next.cost
						break
					}
				}
			}

			if id < ids[cur] {
				result.connect(id, ids[cur], cost)
			}
		}
	}
	return result
}

func combine12(pattern []string, cache map[byte]*graph12) *graph12 {
	n := len(pattern)
	childSize := cache[pattern[0][0]].size
	g := newGraph12(n * childSize)
	offsets := make([][]int, n)
	for r := range offsets {
		offsets[r] = make([]int, n)
	}

	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			child := cache[pattern[r][c]]
			base := len(g.adj)
			offsets[r][c] = base

			for _, es := range child.adj {
				copyEdges := make([]edge12, len(es))
				for i, e := range es {
					copyEdges[i] = edge12{base + e.to, e.cost}
				}
				g.adj = append(g.adj, copyEdges)
			}

			if r > 0 {
				other := cache[pattern[r-1][c]]
				for pos, v := range child.doors[up12] {
					if u, ok := other.doors[down12][pos]; ok {
						g.connect(base+v, offsets[r-1][c]+u, 1)
					}
				}
			}

			if c > 0 {
				other := cache[pattern[r][c-1]]
				for pos, v := range child.doors[left12] {
					if u, ok := other.doors[right12][pos]; ok {
						g.connect(base+v, offsets[r][c-1]+u, 1)
					}
				}
			}

			if r == 0 {
				for pos, v := range child.doors[up12] {
					g.doors[up12][c*childSize+pos] = base + v
				}
			}
			if r == n-1 {
				for pos, v := range child.doors[down12] {
					g.doors[down12][c*childSize+pos] = base + v
				}
			}
			if c == 0 {
				for pos, v := range child.doors[left12] {
					g.doors[left12][r*childSize+pos] = base + v
				}
			}
			if c == n-1 {
				for pos, v := range child.doors[right12] {
					g.doors[right12][r*childSize+pos] = base + v
				}
			}
		}
	}
	return compress12(g)
}

type item12 struct {
	node int
	dist int64
}
type heap12 []item12

func (h heap12) Len() int           { return len(h) }
func (h heap12) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h heap12) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *heap12) Push(x any)        { *h = append(*h, x.(item12)) }
func (h *heap12) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func shortest12(g *graph12) int64 {
	const inf int64 = 1 << 62
	dist := make([]int64, len(g.adj))
	target := make([]bool, len(g.adj))
	for i := range dist {
		dist[i] = inf
	}
	for _, v := range g.doors[right12] {
		target[v] = true
	}
	h := &heap12{}
	heap.Init(h)

	for _, v := range g.doors[left12] {
		if dist[v] == 0 {
			continue
		}
		dist[v] = 0
		heap.Push(h, item12{v, 0})
	}
	for h.Len() > 0 {
		item := heap.Pop(h).(item12)
		v := item.node
		if item.dist != dist[v] {
			continue
		}
		if target[v] {
			return item.dist
		}
		for _, e := range g.adj[v] {
			d := item.dist + e.cost
			if d < dist[e.to] {
				dist[e.to] = d
				heap.Push(h, item12{e.to, d})
			}
		}
	}
	return -1
}

func solve12(lines []string, expansions int) int64 {
	rooms := parseRooms12(lines)
	cache := map[byte]*graph12{}
	for name, room := range rooms {
		cache[name] = mundane12(room.mundane)
	}

	for level := 0; level < expansions; level++ {
		next := map[byte]*graph12{}
		for name, room := range rooms {
			next[name] = combine12(room.recursive, cache)
		}
		cache = next
	}

	workshop := combine12(rooms['T'].recursive, cache)
	return shortest12(workshop)
}

func day12Part1(lines []string) int64 {
	return solve12(lines, 8)
}

func day12Part2(lines []string) int64 {
	return 0
}
