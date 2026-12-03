package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("./2026/day-01/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// _ = line
		fmt.Println(line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println()
}
