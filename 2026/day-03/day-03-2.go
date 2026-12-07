package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("./2026/day-03/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var mapData [][]bool
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		var row []bool
		for index := range line {
			row = append(row, line[index] == '#')
		}

		mapData = append(mapData, row)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	totalSquare := 0
	size := len(mapData)
	for i := 0; i < size; i = i + 1 {
		for j := 0; j < size; j = j + 1 {
			for k := 1; k < size - i && k < size - j; k = k + 1 {
				if mapData[i][j] && mapData[i][j+k] && mapData[i+k][j] && mapData[i+k][j+k] {
					totalSquare = totalSquare + 1
				}

				// Rotate
				for r := 1; r < k; r = r + 1 {
					if mapData[i][j+r] && mapData[i+r][j+k] && mapData[i+k-r][j] && mapData[i+k][j+k-r] {
						totalSquare = totalSquare + 1
					}
				}

			}
		}
	}
	// fmt.Println(mapData)
	fmt.Println(totalSquare)

	fmt.Println()
}

