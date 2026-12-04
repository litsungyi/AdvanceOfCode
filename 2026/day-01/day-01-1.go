package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"sort"
)

func main() {
	file, err := os.Open("./2026/day-01/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	counter := make(map[int]int)
	keys := make([]int, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		number, _ := strconv.Atoi(line)
		val, ok := counter[number]
		if !ok {
			keys = append(keys, number)
		}
		counter[number] = val + 1
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return counter[keys[i]] > counter[keys[j]]
	})

	fmt.Println(len(keys))
	fmt.Println(keys[0]*keys[1]*keys[2])
	fmt.Println(keys[len(keys)-1]*keys[len(keys)-2]*keys[len(keys)-3])

	fmt.Println()
}
