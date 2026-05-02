package funcs

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func ParseInput(path string) (*Graph, error) {
	file, err := os.Open(path)
	if err != nil {
		file, err = os.Open(filepath.Join("testdata", filepath.Base(path)))
		if err != nil {
			return nil, invalidData()
		}
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	graph := &Graph{
		NameToRoom: make(map[string]*Room),
		CoordUsed:  make(map[[2]int]bool),
	}

	var antsSet bool
	var nextCommand string
	var linksStarted bool

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "#") {
			if line == "##start" || line == "##end" {
				if nextCommand != "" {
					return nil, invalidData()
				}
				nextCommand = line
				graph.OriginalLines = append(graph.OriginalLines, line)
				continue
			}
			if strings.HasPrefix(line, "##") {
				return nil, invalidData()
			}
			graph.OriginalLines = append(graph.OriginalLines, line)
			continue
		}

		if !antsSet {
			ants, parseErr := strconv.Atoi(line)
			if parseErr != nil || ants <= 0 {
				return nil, invalidData("invalid number of ants")
			}
			graph.Ants = ants
			antsSet = true
			graph.OriginalLines = append(graph.OriginalLines, line)
			continue
		}

		if strings.Contains(line, " ") {
			if linksStarted {
				return nil, invalidData()
			}
			if err := addRoom(graph, line, nextCommand); err != nil {
				return nil, err
			}
			nextCommand = ""
			graph.OriginalLines = append(graph.OriginalLines, line)
			continue
		}

		if strings.Contains(line, "-") {
			if nextCommand != "" {
				return nil, invalidData()
			}
			linksStarted = true
			if err := addLink(graph, line); err != nil {
				return nil, err
			}
			graph.OriginalLines = append(graph.OriginalLines, line)
			continue
		}

		return nil, invalidData()
	}

	if err := scanner.Err(); err != nil {
		return nil, invalidData()
	}
	if !antsSet {
		return nil, invalidData("invalid number of ants")
	}
	if graph.Start == nil {
		return nil, invalidData("no start room found")
	}
	if graph.End == nil {
		return nil, invalidData("no end room found")
	}
	if nextCommand != "" {
		return nil, invalidData()
	}
	if graph.Start == graph.End {
		return nil, invalidData("start and end rooms are the same")
	}
	return graph, nil
}

func addRoom(graph *Graph, line, command string) error {
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return invalidData()
	}
	name := parts[0]
	if name == "" || strings.HasPrefix(name, "L") || strings.HasPrefix(name, "#") || strings.Contains(name, "-") {
		return invalidData()
	}
	x, errX := strconv.Atoi(parts[1])
	y, errY := strconv.Atoi(parts[2])
	if errX != nil || errY != nil {
		return invalidData()
	}
	if _, exists := graph.NameToRoom[name]; exists {
		return invalidData()
	}
	coordKey := [2]int{x, y}
	if graph.CoordUsed[coordKey] {
		return invalidData()
	}

	room := &Room{Name: name, X: x, Y: y, Index: len(graph.Rooms)}
	graph.Rooms = append(graph.Rooms, room)
	graph.NameToRoom[name] = room
	graph.CoordUsed[coordKey] = true

	if command == "##start" {
		if graph.Start != nil {
			return invalidData()
		}
		graph.Start = room
	}
	if command == "##end" {
		if graph.End != nil {
			return invalidData()
		}
		graph.End = room
	}
	return nil
}

func addLink(graph *Graph, line string) error {
	parts := strings.Split(line, "-")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return invalidData()
	}
	from, foundFrom := graph.NameToRoom[parts[0]]
	to, foundTo := graph.NameToRoom[parts[1]]
	if !foundFrom || !foundTo || from == to || neighborExists(from, to) {
		return invalidData()
	}
	from.Neighbors = append(from.Neighbors, to)
	to.Neighbors = append(to.Neighbors, from)
	return nil
}

func neighborExists(room, other *Room) bool {
	for _, n := range room.Neighbors {
		if n == other {
			return true
		}
	}
	return false
}

func invalidData(reason ...string) error {
	if len(reason) > 0 {
		return fmt.Errorf("ERROR: invalid data format, %s", reason[0])
	}
	return fmt.Errorf("ERROR: invalid data format")
}
