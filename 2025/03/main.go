package main

import (
	"bufio"
	"log"
	"os"
	"strconv"
)

func processLine(line string, maxCount int) int64 {
	log.Printf("%s", line)

	length := len(line)
	if length < maxCount {
		log.Fatalf("Not enough battery: %s", line)
	}

	if length == maxCount {
		converted, _ := strconv.ParseInt(line, 10, 64)
		return converted
	}

	maxIndexTilIndexAndLength := make([][]uint8, length)
	for i := range maxIndexTilIndexAndLength {
		maxIndexTilIndexAndLength[i] = make([]uint8, min(length-i, maxCount)+1)
	}

	for i := length - 1; i >= 0; i-- {
		for j := 1; j <= min(length-i, maxCount); j++ {
			if length-i == j {
				maxIndexTilIndexAndLength[i][j] = uint8(i)
			} else if line[i] >= line[maxIndexTilIndexAndLength[i+1][j]] {
				maxIndexTilIndexAndLength[i][j] = uint8(i)
			} else {
				maxIndexTilIndexAndLength[i][j] = maxIndexTilIndexAndLength[i+1][j]
			}
		}
	}

	result := make([]byte, maxCount)
	maxIndex := maxIndexTilIndexAndLength[0][maxCount]
	for i := range maxCount {
		result[i] = line[maxIndex]
		if int(maxIndex)+1 < length {
			maxIndex = maxIndexTilIndexAndLength[maxIndex+1][maxCount-i-1]
		}
	}

	converted, _ := strconv.ParseInt(string(result), 10, 64)
	return converted
}

func main() {
	maxCount, err := strconv.ParseInt(os.Args[2], 10, 0)
	if err != nil {
		log.Fatalf("Error max count argument: %v", os.Args[2])
	}
	file, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatalf("Error opening file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	finalResult := int64(0)
	for scanner.Scan() {
		line := scanner.Text()
		result := processLine(line, int(maxCount))
		log.Printf("Result: %d", result)
		finalResult += result
	}

	if err := scanner.Err(); err != nil {
		log.Fatalf("Error during scanning: %v", err)
	}

	log.Printf("Answer: %d", finalResult)
}
