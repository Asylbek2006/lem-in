package main

import (
	"fmt"
	"os"

	"lemin/funcs"
)

func main() {
	if err := funcs.Run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}
