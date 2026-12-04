package main

import (
	"bufio"
	"log"
	"os"
)

const TREE rune = '#'
const GROUND rune = '.'

func main() {
	var maps [][]rune

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		maps = append(maps, []rune(line))
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error scanning the file: %v", err)
	}

	log.Printf("Answer: %d", countSquares(maps))
}

func countSquares(maps [][]rune) int {
	result := 0
	length_x := len(maps[0])
	length_y := len(maps)

	for i := range length_x {
		for j := range length_y {
			if maps[i][j] != TREE {
				continue
			}
			for distance := 1; distance < min(length_x, length_y); distance++ {
				result += countSquaresFrom(maps, i, j, distance)
			}
		}
	}

	return result
}

func countSquaresFrom(maps [][]rune, x, y int, distance int) int {
	count := 0

	length_x := len(maps[0])
	length_y := len(maps)

	if distance <= 0 {
		return 0
	}

	if maps[x][y] != TREE {
		return 0
	}

	for v := range distance {
		h := distance - v

		top_right_x := x + h
		top_right_y := y + v
		bottom_left_x := x - v
		bottom_left_y := y + h
		bottom_right_x := top_right_x - v
		bottom_right_y := top_right_y + h
		if !isInRange(0, length_x, top_right_x) ||
			!isInRange(0, length_y, top_right_y) ||
			!isInRange(0, length_x, bottom_left_x) ||
			!isInRange(0, length_y, bottom_left_y) ||
			!isInRange(0, length_x, bottom_right_x) ||
			!isInRange(0, length_y, bottom_right_y) {
			continue
		}
		if maps[top_right_x][top_right_y] == TREE &&
			maps[bottom_left_x][bottom_left_y] == TREE &&
			maps[bottom_right_x][bottom_right_y] == TREE {
			count++
		}
	}

	return count
}

func isInRange(minInclusive, maxExclusive, number int) bool {
	return number >= minInclusive && number < maxExclusive
}
