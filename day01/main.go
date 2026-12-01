package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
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

// multiply the 3 most common ids from the list
func part1(lines []string) int {
	// count how often each id appears
	// non existant key is 0 so this works
	count := map[int]int{}
	for _, line := range lines {
		id, _ := strconv.Atoi(strings.TrimSpace(line))
		count[id]++
	}

	// sort ids from most to least common
	ids := slices.Collect(maps.Keys(count))
	slices.SortFunc(ids, func(a, b int) int {
		return count[b] - count[a]
	})

	return ids[0] * ids[1] * ids[2]
}

// multiply 3 least common ids from the list
func part2(lines []string) int {
	// count how often each id appears
	// non existant key is 0 so this works
	count := map[int]int{}
	for _, line := range lines {
		id, _ := strconv.Atoi(strings.TrimSpace(line))
		count[id]++
	}

	// sort ids from most to least common
	ids := slices.Collect(maps.Keys(count))
	slices.SortFunc(ids, func(a, b int) int {
		return count[a] - count[b]
	})

	return ids[0] * ids[1] * ids[2]
}
