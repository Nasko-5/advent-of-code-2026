package main

import (
	"fmt"
	"math"
	"os"
)

func parseInput(path string) []int {
	text, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	if text[len(text)-1] == '\n' {
		text = text[:len(text)-1] // remove trailing newline
	}
	// long string of the letters 'r' 'o' 'y' 'g' 'b' and 'v'
	// assign each letter a number from 0 to 5
	numbers := []int{}
	for _, c := range text {
		switch c {
		case 'r':
			numbers = append(numbers, 0)
		case 'o':
			numbers = append(numbers, 1)
		case 'y':
			numbers = append(numbers, 2)
		case 'g':
			numbers = append(numbers, 3)
		case 'b':
			numbers = append(numbers, 4)
		case 'v':
			numbers = append(numbers, 5)
		default:
			panic("invalid character")
		}
	}
	return numbers
}

func main() {
	numbers := parseInput("./real.txt")
	position := 0

	for _, command := range numbers {
		moveby := (command - position) % 6
		fmt.Println(moveby)
		if moveby < 0 {
			moveby = 6-int(math.Abs(float64(moveby))) 
		}
		if moveby == 0 {
			moveby = 6
		}
		fmt.Printf("command %d | moveby %d | position %d\n", command, moveby, position)
		position += moveby
		fmt.Printf("new position (mod) %d\n", position%6)
	}

	fmt.Println(position)
}
