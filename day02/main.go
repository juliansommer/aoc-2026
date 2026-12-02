package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	file := "input.txt"
	if len(os.Args) > 1 {
		file = os.Args[1] // e.g. example.txt
	}
	data, err := os.ReadFile(file)
	if err != nil {
		panic(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(lines []string) int {
	waypoints := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	count := 0
	current := 0 // starts from red

	for _, c := range lines[0] {
		target := waypoints[c]
		distance := (target - current + 6) % 6
		if target == current {
			distance = 6
		}
		count += distance
		current = target
	}

	return count
}

func part2(lines []string) int {
	return 0
	// want to rearrange the input to make it travel max distance
}
