package main

import (
	"bufio"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Range struct {
	from uint
	to   uint
}

func (r Range) inRange(target uint) bool {
	return target >= r.from && target <= r.to
}

func (r Range) intersect(target Range) bool {
	return target.from <= r.to && target.to >= r.from
}

func (r Range) merge(target Range) *Range {
	return &Range{
		min(r.from, target.from),
		max(r.to, target.to),
	}
}

func parseRange(rangeStr string) Range {
	split := strings.Split(rangeStr, "-")
	from, _ := strconv.ParseUint(split[0], 10, 0)
	to, _ := strconv.ParseUint(split[1], 10, 0)
	return Range{uint(from), uint(to)}
}

func mergeRanges(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a, b Range) int {
		return int(a.from - b.from)
	})
	var result []Range
	var currentRange *Range
	for _, theRange := range ranges {
		if currentRange == nil {
			currentRange = &theRange
		} else if currentRange.intersect(theRange) {
			currentRange = currentRange.merge(theRange)
		} else {
			result = append(result, *currentRange)
			currentRange = &theRange
		}
	}
	result = append(result, *currentRange)

	return result
}

func sumRanges(ranges []Range) uint {
	result := uint(0)

	for _, theRange := range ranges {
		result += theRange.to - theRange.from + 1
	}

	return result
}

func main() {
	countTotal, err := strconv.ParseBool(os.Args[2])
	if err != nil {
		log.Fatalf("go run main.go <file_path> <boolean: countTotal>")
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var ranges []Range
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		ranges = append(ranges, parseRange(line))
	}
	mergedRanges := mergeRanges(ranges)

	totalResult := uint(0)

	if countTotal {
		totalResult = sumRanges(mergedRanges)
	} else {
		for scanner.Scan() {
			line := scanner.Text()
			target, _ := strconv.ParseUint(line, 10, 0)
			convertedTarget := uint(target)
			found, isFound := slices.BinarySearchFunc(mergedRanges, convertedTarget, func(r Range, t uint) int {
				return int(r.from - t)
			})
			if isFound || (found > 0 && mergedRanges[found-1].inRange(convertedTarget)) {
				totalResult += 1
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error during scanning: %v", err)
	}

	log.Printf("Answer: %d", totalResult)
}
