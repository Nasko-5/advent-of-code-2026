package main

import (
	"cmp"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func splitLines(path string) []string {
	buff, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Failed to read the file! %v", err)
	}
	text := string(buff)
	// Split lines and remove the trailing empty element, if present.
	_split := strings.Replace(text, "\r", "", -1)
	split := strings.Split(_split, "\n")

	if split[len(split)-1] == "" {
		split = split[:len(split)-1]
	}
	return split
}

func convertLinesToInt(s []string) []int {
	converted := make([]int, len(s))
	for i := range len(s) {
		c, err := strconv.Atoi(s[i])
		if err != nil {
			log.Fatalf("Failed to parse line %d \"%s\"! %v", i, s[i], err)
		}
		converted[i] = c
	}
	return converted
}

func main() {
	numbers := convertLinesToInt(splitLines("./real.txt"))
	counts := make(map[int]int)
	for _, num := range numbers {
		counts[num] = counts[num] + 1
	}
	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(counts[a], counts[b]),
			cmp.Compare(a, b),
		)
	})
	// print keys
	for _, k := range keys {
		log.Printf("%d: %d", k, counts[k])
	}
	// part 1 answer
	//answer := keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]
	// pasrt 2 answer
	answer := keys[0] * keys[1] * keys[2]
	log.Printf("The answer is %d", answer)
}
