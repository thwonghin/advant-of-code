package main

import (
	"bufio"
	"cmp"
	"log"
	"os"
	"slices"
)

var waypointLocations = map[rune]uint{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

// pick "r" to be the first waypoint that has the longest distance
// and then sort the rest in desc order
var rearrangePriority = map[rune]uint{'r': 0, 'v': 1, 'b': 2, 'g': 3, 'y': 4, 'o': 5}

func main() {
	if len(os.Args) < 2 || (os.Args[1] != "normal" && os.Args[1] != "rearrange") {
		log.Fatalf("Usage: go run main.go <mode>; <mode> is either `normal` or `rearrange`")
	}

	var program string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		program += scanner.Text()
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error scanning the file: %v", err)
	}

	if os.Args[1] == "rearrange" {
		program = rearrangeProgram(program)
	}
	log.Printf("Program: %s", program)
	log.Printf("Total Distance: %d", calculateDistance(program))
}

func rearrangeProgram(program string) string {
	runes := []rune(program)
	slices.SortFunc(runes, func(i, j rune) int {
		return cmp.Compare(rearrangePriority[i], rearrangePriority[j])
	})

	return string(runes)
}

func calculateDistance(program string) uint {
	var currentWaypoint rune = 'r'
	totalDistance := uint(0)

	for _, waypoint := range program {
		nextLocation := waypointLocations[rune(waypoint)]
		currentLocation := waypointLocations[currentWaypoint]
		if nextLocation > currentLocation {
			totalDistance += (nextLocation - currentLocation)
		} else {
			totalDistance += (6 - (currentLocation - nextLocation))
		}
		currentWaypoint = rune(waypoint)
	}

	return totalDistance
}
