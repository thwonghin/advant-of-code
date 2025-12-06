package main

import (
	"bufio"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
)

func getBoundaries(operationLine string) []uint {
	var boundaries []uint
	for i, char := range []byte(operationLine) {
		if char != ' ' {
			boundaries = append(boundaries, uint(i))
		}
	}

	return boundaries
}

func splitByBoundaries(line string, boundaries []uint) []string {
	count := len(boundaries)
	result := make([]string, count)

	for i := 0; i < count-1; i++ {
		result[i] = line[boundaries[i] : boundaries[i+1]-1]
	}
	result[count-1] = line[boundaries[count-1]:]

	return result
}

func calculate(numbers [][]uint, operations []string) uint64 {
	finalAnswer := uint64(0)

	for i, operation := range operations {
		answer := uint64(numbers[i][0])
		numberCount := len(numbers[i])
		for j := 1; j < numberCount; j++ {
			switch operation {
			case "+":
				answer += uint64(numbers[i][j])
			case "*":
				answer *= uint64(numbers[i][j])
			}
		}
		finalAnswer += answer
	}

	return finalAnswer
}

func cleanEmptyString(parts []string) []string {
	var result []string

	for _, part := range parts {
		if strings.Trim(part, " ") == "" {
			continue
		}
		result = append(result, part)
	}

	return result
}

func parseNumbersHorizontal(partsList [][]string) [][]uint {
	count := len(partsList[0])
	length := len(partsList)
	result := make([][]uint, count)

	for i := range count {
		result[i] = make([]uint, length)
		for j := range length {
			parsed, _ := strconv.ParseUint(strings.Trim(partsList[j][i], " "), 10, 0)
			result[i][j] = uint(parsed)
		}
	}

	return result
}

func parseNumbersVertical(partsList [][]string) [][]uint {
	count := len(partsList[0])
	length := len(partsList)
	result := make([][]uint, count)

	for i := range result {
		columns := make([][]byte, length)
		for j := range length {
			columns[j] = []byte(partsList[j][i])
		}
		digitCount := len(slices.MaxFunc(columns, func(a, b []byte) int {
			return len(a) - len(b)
		}))

		columnResults := make([]uint, digitCount)
		for k := range digitCount {
			var result []byte
			for j := range length {
				if k < len(columns[j]) {
					char := columns[j][k]
					if char != ' ' {
						result = append(result, char)
					}
				}
			}
			parsed, err := strconv.ParseUint(string(result), 10, 0)
			if err != nil {
				log.Fatalf("%v", err)
			}
			columnResults[k] = uint(parsed)
		}

		result[i] = columnResults
	}

	return result
}

func main() {
	isVertical, err := strconv.ParseBool(os.Args[2])
	if err != nil {
		log.Fatalf("go run main.go <file_path> <boolean: isVertical>")
	}

	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var rawLines []string
	for scanner.Scan() {
		line := scanner.Text()
		rawLines = append(rawLines, line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatalf("Error during scanning: %v", err)
	}

	totalLines := len(rawLines)

	boundaries := getBoundaries(rawLines[totalLines-1])
	rawSplits := make([][]string, totalLines-1)
	for i, rawLine := range rawLines[:totalLines-1] {
		rawSplits[i] = splitByBoundaries(rawLine, boundaries)
	}
	operations := cleanEmptyString(strings.Split(rawLines[totalLines-1], " "))
	var numbers [][]uint
	if isVertical {
		numbers = parseNumbersVertical(rawSplits)
	} else {
		numbers = parseNumbersHorizontal(rawSplits)
	}

	totalResult := calculate(numbers, operations)

	log.Printf("Answer: %d", totalResult)
}
