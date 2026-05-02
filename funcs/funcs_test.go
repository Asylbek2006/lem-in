package funcs

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseInputValid(t *testing.T) {
	input := filepath.Join("..", "testdata", "valid01.txt")
	content := `3
##start
A 0 0
B 1 0
##end
C 2 0
A-B
B-C
`
	if err := os.WriteFile(input, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	graph, err := ParseInput(input)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if graph.Ants != 3 {
		t.Fatalf("expected 3 ants, got %d", graph.Ants)
	}
	if graph.Start.Name != "A" {
		t.Fatalf("expected start A, got %s", graph.Start.Name)
	}
	if graph.End.Name != "C" {
		t.Fatalf("expected end C, got %s", graph.End.Name)
	}
	if len(graph.Rooms) != 3 {
		t.Fatalf("expected 3 rooms, got %d", len(graph.Rooms))
	}
}

func TestParseInputInvalid(t *testing.T) {
	input := filepath.Join("..", "testdata", "invalid01.txt")
	content := `0
##start
A 0 0
##end
B 1 0
A-B
`
	if err := os.WriteFile(input, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	_, parseErr := ParseInput(input)
	if parseErr == nil || !strings.Contains(parseErr.Error(), "ERROR: invalid data format") {
		t.Fatalf("expected invalid data format, got %v", parseErr)
	}
}

func TestRejectsUnknownDoubleHashCommand(t *testing.T) {
	input := filepath.Join(t.TempDir(), "bad-command.txt")
	content := `1
##start
A 0 0
##middle
B 1 0
##end
C 2 0
A-C
`
	if err := os.WriteFile(input, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := ParseInput(input)
	if err == nil {
		t.Fatal("expected unknown ## command to fail")
	}
}

func TestFindDisjointPaths(t *testing.T) {
	graph := &Graph{
		NameToRoom: make(map[string]*Room),
		CoordUsed:  make(map[[2]int]bool),
	}
	graph.Start = &Room{Name: "start", Index: 0}
	graph.End = &Room{Name: "end", Index: 1}
	a := &Room{Name: "A", Index: 2}
	b := &Room{Name: "B", Index: 3}
	graph.Rooms = []*Room{graph.Start, graph.End, a, b}
	graph.Start.Neighbors = []*Room{a, b}
	a.Neighbors = []*Room{graph.Start, graph.End}
	b.Neighbors = []*Room{graph.Start, graph.End}
	graph.End.Neighbors = []*Room{a, b}

	paths, err := FindDisjointPaths(graph)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(paths) != 2 {
		t.Fatalf("expected 2 paths, got %d", len(paths))
	}
}

func TestBuildMoves(t *testing.T) {
	start := &Room{Name: "start"}
	mid := &Room{Name: "M"}
	end := &Room{Name: "end"}
	path := []*Room{start, mid, end}
	moves := BuildMoves([][]*Room{path}, 2)
	if len(moves) != 3 {
		t.Fatalf("expected 3 turns, got %d", len(moves))
	}
	expected := []string{"L1-M", "L1-end L2-M", "L2-end"}
	for i, turn := range expected {
		if moves[i] != turn {
			t.Fatalf("turn %d expected %q got %q", i+1, turn, moves[i])
		}
	}
}

func TestAuditExamplesTurnLimits(t *testing.T) {
	tests := []struct {
		file     string
		maxTurns int
	}{
		{"example00.txt", 6},
		{"example01.txt", 8},
		{"example02.txt", 11},
		{"example03.txt", 6},
		{"example04.txt", 6},
		{"example05.txt", 8},
	}

	for _, tt := range tests {
		t.Run(tt.file, func(t *testing.T) {
			graph, err := ParseInput(filepath.Join("..", "testdata", tt.file))
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			paths, err := FindDisjointPaths(graph)
			if err != nil {
				t.Fatalf("path search failed: %v", err)
			}
			moves := BuildMoves(paths, graph.Ants)
			if len(moves) > tt.maxTurns {
				t.Fatalf("%s took %d turns, want at most %d", tt.file, len(moves), tt.maxTurns)
			}
			assertMovesValid(t, graph, moves)
		})
	}
}

func TestBadExamplesReturnError(t *testing.T) {
	for _, file := range []string{"badexample00.txt", "badexample01.txt"} {
		t.Run(file, func(t *testing.T) {
			var out bytes.Buffer
			err := Run([]string{filepath.Join("..", "testdata", file)}, &out)
			if err == nil || err.Error() != "ERROR: invalid data format" {
				t.Fatalf("expected invalid data format, got %v", err)
			}
		})
	}
}

func assertMovesValid(t *testing.T, graph *Graph, moves []string) {
	t.Helper()
	roomByAnt := make(map[string]string)
	for _, turn := range moves {
		occupied := make(map[string]bool)
		tunnelUsed := make(map[string]bool)
		for _, move := range strings.Fields(turn) {
			if !strings.HasPrefix(move, "L") || !strings.Contains(move, "-") {
				t.Fatalf("bad move format: %q", move)
			}
			parts := strings.SplitN(strings.TrimPrefix(move, "L"), "-", 2)
			ant, to := parts[0], parts[1]
			if _, ok := graph.NameToRoom[to]; !ok {
				t.Fatalf("unknown destination room %q", to)
			}
			from := roomByAnt[ant]
			if from == "" {
				from = graph.Start.Name
			}
			if !hasTunnel(graph, from, to) {
				t.Fatalf("ant %s moved through missing tunnel %s-%s", ant, from, to)
			}
			tunnel := normalizedTunnel(from, to)
			if tunnelUsed[tunnel] {
				t.Fatalf("tunnel %s used more than once in turn %q", tunnel, turn)
			}
			tunnelUsed[tunnel] = true
			if to != graph.End.Name {
				if occupied[to] {
					t.Fatalf("room %s has multiple ants in turn %q", to, turn)
				}
				occupied[to] = true
				roomByAnt[ant] = to
			} else {
				roomByAnt[ant] = to
			}
		}
	}
	if len(roomByAnt) != graph.Ants {
		t.Fatalf("expected %d ants moved, got %d", graph.Ants, len(roomByAnt))
	}
	for ant, room := range roomByAnt {
		if room != graph.End.Name {
			t.Fatalf("ant %s finished in %s, want %s", ant, room, graph.End.Name)
		}
	}
}

func hasTunnel(graph *Graph, from, to string) bool {
	room := graph.NameToRoom[from]
	for _, neighbor := range room.Neighbors {
		if neighbor.Name == to {
			return true
		}
	}
	return false
}

func normalizedTunnel(a, b string) string {
	if a < b {
		return a + "-" + b
	}
	return b + "-" + a
}
