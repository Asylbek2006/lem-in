package funcs

import (
	"fmt"
	"strings"
)

func BuildMoves(paths [][]*Room, ants int) []string {
	counts := AssignAnts(paths, ants)
	positions := make([][]int, len(paths))
	for i, path := range paths {
		positions[i] = make([]int, len(path))
	}

	remaining := make([]int, len(counts))
	copy(remaining, counts)

	nextAnt := 1
	var movesPerTurn []string

	for {
		var turn []string
		for pi, path := range paths {
			pos := positions[pi]
			pathLen := len(path)
			if pathLen == 2 {
				if remaining[pi] > 0 {
					antID := nextAnt
					nextAnt++
					remaining[pi]--
					turn = append(turn, fmt.Sprintf("L%d-%s", antID, path[1].Name))
				}
				continue
			}
			for idx := pathLen - 2; idx >= 1; idx-- {
				antID := pos[idx]
				if antID == 0 {
					continue
				}
				if idx+1 == pathLen-1 {
					pos[idx] = 0
					turn = append(turn, fmt.Sprintf("L%d-%s", antID, path[idx+1].Name))
					continue
				}
				if pos[idx+1] == 0 {
					pos[idx+1] = antID
					pos[idx] = 0
					turn = append(turn, fmt.Sprintf("L%d-%s", antID, path[idx+1].Name))
				}
			}
			if remaining[pi] > 0 && pos[1] == 0 {
				antID := nextAnt
				nextAnt++
				remaining[pi]--
				pos[1] = antID
				turn = append(turn, fmt.Sprintf("L%d-%s", antID, path[1].Name))
			}
		}

		if len(turn) == 0 {
			break
		}
		movesPerTurn = append(movesPerTurn, strings.Join(turn, " "))
		if allDone(paths, positions, remaining) {
			break
		}
	}
	return movesPerTurn
}

func AssignAnts(paths [][]*Room, ants int) []int {
	counts := make([]int, len(paths))
	for ants > 0 {
		best := 0
		bestScore := pathScore(paths[0], counts[0])
		for i := 1; i < len(paths); i++ {
			score := pathScore(paths[i], counts[i])
			if score < bestScore {
				best = i
				bestScore = score
			}
		}
		counts[best]++
		ants--
	}
	return counts
}

func pathScore(path []*Room, assigned int) int {
	return len(path) - 1 + assigned
}

func allDone(paths [][]*Room, positions [][]int, remaining []int) bool {
	for i, path := range paths {
		if remaining[i] > 0 {
			return false
		}
		for j := 1; j < len(path)-1; j++ {
			if positions[i][j] != 0 {
				return false
			}
		}
	}
	return true
}
