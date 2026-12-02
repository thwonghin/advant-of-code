package main

import (
	"bufio"
	"cmp"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	if len(os.Args) < 3 || (os.Args[2] != "asc" && os.Args[2] != "desc") {
		log.Fatalf("Usage: go run main.go <input.txt> <mode>; <mode> is either asc or desc")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	idCounts := countIds(file)
	sorted := sortCounts(idCounts, os.Args[2] == "asc")
	log.Printf("Answer: %d", uint(sorted[0].Id)*uint(sorted[1].Id)*uint(sorted[2].Id))
}

func countIds(file *os.File) map[uint16]uint {
	idCounts := map[uint16]uint{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		rawLine := scanner.Text()
		id, err := strconv.ParseUint(rawLine, 10, 16)
		if err != nil {
			log.Fatalf("Error parsing %s: %v", rawLine, err)
		}

		convertedId := uint16(id)
		count, exists := idCounts[convertedId]
		if !exists {
			idCounts[convertedId] = 1
		} else {
			idCounts[convertedId] = count + 1
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error scanning the file: %v", err)
	}

	return idCounts
}

type IdCountPair struct {
	Id    uint16
	Count uint
}

func sortCounts(counts map[uint16]uint, asc bool) []IdCountPair {
	pairs := make([]IdCountPair, 0, len(counts))
	for k, v := range counts {
		pairs = append(pairs, IdCountPair{k, v})
	}

	slices.SortFunc(pairs, func(a, b IdCountPair) int {
		if asc {
			return cmp.Compare(a.Count, b.Count)
		}
		return cmp.Compare(b.Count, a.Count)
	})

	return pairs
}
