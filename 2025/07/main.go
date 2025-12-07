package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func main() {
	isQuantum, err := strconv.ParseBool(os.Args[2])
	if err != nil {
		log.Fatalf("go run main.go <file_path> <boolean: isQuantum>")
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	line := []byte(scanner.Text())
	beamPositionsSt := make(map[int]int)
	for i, rawByte := range line {
		if rawByte == 'S' {
			beamPositionsSt[i] = 1
			break
		}
	}

	totalHits := 0

	for scanner.Scan() {
		line := []byte(scanner.Text())
		nextBeamPositions := make(map[int]int)
		hits := 0
		for beamPosition, count := range beamPositionsSt {
			switch line[beamPosition] {
			case '.':
				nextBeamPositions[beamPosition] += count
			case '^':
				hits += 1
				if beamPosition-1 >= 0 {
					nextBeamPositions[beamPosition-1] += count
				}
				if beamPosition+1 < len(line) {
					nextBeamPositions[beamPosition+1] += count
				}
			default:
				log.Fatalf("Unknonw char: %c", line[beamPosition])
			}
		}
		totalHits += hits
		log.Printf("%v", nextBeamPositions)
		beamPositionsSt = nextBeamPositions
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error during scanning: %v", err)
	}

	totalResult := 0

	if isQuantum {
		for _, count := range beamPositionsSt {
			totalResult += count
		}
	} else {
		totalResult = totalHits
	}
	log.Printf("Answer: %d", totalResult)
}
