package main

import (
	"log"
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
	numbers := convertLinesToInt(splitLines("./example1.txt"))
	slices.Sort(numbers)
	// most common three
	common := numbers[len(numbers)-3:]
	answer := common[0] * common[1] * common[2]
	log.Printf("The answer is %d", answer)
}
