package main

import (
	"bufio"
	"fmt"
	"os"
)

type Color = int

const(
	Red    Color = iota
	Violet
	Blue
	Green
	Yellow
	Orange
	Max
)

func main() {
	file, err := os.Open("./2026/day-02/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	counts := make([]int, Max)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		for step := range line {
			switch line[step] {
				case 'r':
					counts[Red] = counts[Red] + 1
				case 'o':
					counts[Orange] = counts[Orange] + 1
				case 'y':
					counts[Yellow] = counts[Yellow] + 1
				case 'g':
					counts[Green] = counts[Green] + 1
				case 'b':
					counts[Blue] = counts[Blue] + 1
				case 'v':
					counts[Violet] = counts[Violet] + 1
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	totalMove := 1
	nextOffset := 0
    for index := range counts {
        if (counts[index] == 0) {
			nextOffset = nextOffset - 1
			continue
		}

		totalMove = totalMove + (counts[index] - 1) * Max + nextOffset
		nextOffset = Max - 1
	}
	totalMove = totalMove + nextOffset
	fmt.Println(totalMove)
	fmt.Println()
}

