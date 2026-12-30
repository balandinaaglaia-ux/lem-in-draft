package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run . <file>")
		os.Exit(1)
	}
	if err := run(os.Args[1]); err != nil {
		fmt.Println("ERROR: invalid data format,", err)
		os.Exit(1)
	}
}

func run(filename string) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("cannot read file: %w", err)
	}
	content := strings.TrimRight(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")

	farm, err := Parse(content)
	if err != nil {
		return err
	}
	paths, turns, err := Solve(farm)
	if err != nil {
		return err
	}

	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	fmt.Fprintf(out, "%s\n\n", content)
	Simulate(out, farm, paths, turns)
	return nil
}
