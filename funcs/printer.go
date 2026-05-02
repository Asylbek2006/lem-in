package funcs

import (
	"fmt"
	"io"
)

func Run(args []string, out io.Writer) error {
	if len(args) != 1 {
		return invalidData()
	}

	graph, err := ParseInput(args[0])
	if err != nil {
		return err
	}

	paths, err := FindDisjointPaths(graph)
	if err != nil {
		return err
	}

	PrintGraph(out, graph)
	fmt.Fprintln(out)
	for _, turn := range BuildMoves(paths, graph.Ants) {
		fmt.Fprintln(out, turn)
	}
	return nil
}

func PrintGraph(out io.Writer, graph *Graph) {
	for _, line := range graph.OriginalLines {
		fmt.Fprintln(out, line)
	}
}
