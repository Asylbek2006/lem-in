package funcs

import "sort"

func FindDisjointPaths(graph *Graph) ([][]*Room, error) {
	if graph.Start == nil || graph.End == nil || graph.Start == graph.End {
		return nil, invalidData()
	}

	candidates := allSimplePaths(graph)
	best := bestPathSet(candidates, graph.Ants)
	if len(best) == 0 {
		return nil, invalidData()
	}
	return best, nil
}

func allSimplePaths(graph *Graph) [][]*Room {
	var paths [][]*Room
	visited := map[*Room]bool{graph.Start: true}
	var dfs func(*Room, []*Room)

	dfs = func(room *Room, path []*Room) {
		if len(paths) >= 20000 {
			return
		}
		if room == graph.End {
			cp := make([]*Room, len(path))
			copy(cp, path)
			paths = append(paths, cp)
			return
		}
		for _, next := range room.Neighbors {
			if visited[next] {
				continue
			}
			visited[next] = true
			dfs(next, append(path, next))
			delete(visited, next)
		}
	}

	dfs(graph.Start, []*Room{graph.Start})
	sort.SliceStable(paths, func(i, j int) bool {
		if len(paths[i]) != len(paths[j]) {
			return len(paths[i]) < len(paths[j])
		}
		return pathName(paths[i]) < pathName(paths[j])
	})
	return paths
}

func bestPathSet(candidates [][]*Room, ants int) [][]*Room {
	var best [][]*Room
	bestTurns := 0
	used := make(map[*Room]bool)

	var search func(int, [][]*Room)
	search = func(index int, chosen [][]*Room) {
		if len(chosen) > 0 {
			turns := TurnsForPaths(chosen, ants)
			if len(best) == 0 || turns < bestTurns || (turns == bestTurns && betterTie(chosen, best)) {
				best = clonePaths(chosen)
				bestTurns = turns
			}
		}
		if index >= len(candidates) {
			return
		}
		for i := index; i < len(candidates); i++ {
			path := candidates[i]
			if !compatible(path, used) {
				continue
			}
			markPath(path, used, true)
			search(i+1, append(chosen, path))
			markPath(path, used, false)
		}
	}

	search(0, nil)
	sort.SliceStable(best, func(i, j int) bool {
		return best[i][1].Index < best[j][1].Index
	})
	return best
}

func compatible(path []*Room, used map[*Room]bool) bool {
	for i := 1; i < len(path)-1; i++ {
		if used[path[i]] {
			return false
		}
	}
	return true
}

func markPath(path []*Room, used map[*Room]bool, value bool) {
	for i := 1; i < len(path)-1; i++ {
		if value {
			used[path[i]] = true
		} else {
			delete(used, path[i])
		}
	}
}

func TurnsForPaths(paths [][]*Room, ants int) int {
	counts := AssignAnts(paths, ants)
	turns := 0
	for i, count := range counts {
		if count == 0 {
			continue
		}
		pathTurns := len(paths[i]) - 2 + count
		if pathTurns > turns {
			turns = pathTurns
		}
	}
	return turns
}

func betterTie(candidate, current [][]*Room) bool {
	if len(candidate) != len(current) {
		return len(candidate) > len(current)
	}
	return totalPathLength(candidate) < totalPathLength(current)
}

func totalPathLength(paths [][]*Room) int {
	total := 0
	for _, path := range paths {
		total += len(path)
	}
	return total
}

func clonePaths(paths [][]*Room) [][]*Room {
	out := make([][]*Room, len(paths))
	copy(out, paths)
	return out
}

func pathName(path []*Room) string {
	name := ""
	for _, room := range path {
		name += room.Name + "\x00"
	}
	return name
}
