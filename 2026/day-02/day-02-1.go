package main

import (
	"bufio"
	"fmt"
	"os"
)

type Color = int

const(
	Red    Color = iota
	Orange
	Yellow
	Green
	Blue
	Violet
	Max
)

func main() {
	file, err := os.Open("./2026/day-02/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	totalMove := 0
	current := Red
	next := Red
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		for step := range line {
			switch line[step] {
				case 'r':
					next = Red
				case 'o':
					next = Orange
				case 'y':
					next = Yellow
				case 'g':
					next = Green
				case 'b':
					next = Blue
				case 'v':
					next = Violet
			}

			move := next - current
			if move <= 0 {
				move = move + Max
			}

			totalMove = totalMove + move
			fmt.Println(line[step], current, next, move, totalMove)
			current = next
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(totalMove)
	fmt.Println()
}
