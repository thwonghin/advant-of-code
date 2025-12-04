package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

const MAX_COUNT = 4
const PAPER_ROLL = '@'
const EMPTY = '.'

func lineToBools(line string) []bool {
	lineInBytes := []byte(line)
	result := make([]bool, len(line))
	for i, singleByte := range lineInBytes {
		switch singleByte {
		case PAPER_ROLL:
			result[i] = true
		case EMPTY:
			result[i] = false
		default:
			log.Fatalf("Unknown character %c", singleByte)
		}
	}

	return result
}

func constructCounts(grid [][]bool) [][]uint8 {
	height := len(grid)
	width := len(grid[0])
	counts := make([][]uint8, height)
	for i := range counts {
		counts[i] = make([]uint8, width)
	}

	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			if !grid[i][j] {
				continue
			}
			if i > 0 {
				counts[i-1][j] += 1
				if j > 0 {
					counts[i-1][j-1] += 1
				}
				if j < width-1 {
					counts[i-1][j+1] += 1
				}
			}
			if j > 0 {
				counts[i][j-1] += 1
			}
			if j < width-1 {
				counts[i][j+1] += 1
			}
			if i < height-1 {
				counts[i+1][j] += 1
				if j > 0 {
					counts[i+1][j-1] += 1
				}
				if j < width-1 {
					counts[i+1][j+1] += 1
				}
			}
		}
	}

	// for i := 0; i < height; i++ {
	// 	log.Printf("%v", counts[i])
	// }

	return counts
}

func remove(grid [][]bool, counts [][]uint8) uint16 {
	result := uint16(0)
	height := len(counts)
	width := len(counts[0])

	for i := 0; i < height; i++ {
		for j := 0; j < width; j++ {
			if grid[i][j] && counts[i][j] < MAX_COUNT {
				result += 1
				// remove
				grid[i][j] = false
			}
			// reset
			counts[i][j] = 0
		}
	}

	return result
}

func main() {
	canRemove, err := strconv.ParseBool(os.Args[2])
	if err != nil {
		log.Fatalf("go run main.go <file_path> <boolean: canRemove>")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var grid [][]bool
	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, lineToBools(line))
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error during scanning: %v", err)
	}

	counts := constructCounts(grid)
	result := remove(grid, counts)
	if !canRemove {
		log.Printf("Answer: %d", result)
		return
	}

	totalResult := result
	for {
		counts := constructCounts(grid)
		result := remove(grid, counts)
		if result == 0 {
			break
		}
		log.Printf("Result: %d", result)
		totalResult += result
	}

	log.Printf("Answer: %d", totalResult)
}
