package main

import "core:bufio"
import "core:fmt"
import "core:os"
import "core:bytes"

TREE :: '#'

main :: proc() {
	maps: [dynamic][]byte
	defer delete(maps)

	scanner: bufio.Scanner
	bufio.scanner_init(&scanner, os.to_reader(os.stdin))
	defer bufio.scanner_destroy(&scanner)

	for bufio.scanner_scan(&scanner) {
		append(&maps, bytes.clone(bufio.scanner_bytes(&scanner)))
	}

	if err := bufio.scanner_error(&scanner); err != nil {
        fmt.eprintln("error:", err)
    }

 	fmt.printfln("Answer: %d", countSquares(maps))
}

countSquares :: proc(maps: [dynamic][]byte) -> int {
	result := 0
	length_x := len(maps[0])
	length_y := len(maps)

	for i in 0..<length_x {
		for j in 0..<length_y {
			if maps[i][j] != TREE {
				continue
			}
			for distance in 1..<min(length_x, length_y) {
				result += countSquaresFrom(maps, i, j, distance)
			}
		}
	}

	return result
}

countSquaresFrom :: proc(maps: [dynamic][]byte, x, y, distance: int) -> int {
	count := 0

	length_x := len(maps[0])
	length_y := len(maps)

	if distance <= 0 {
		return 0
	}

	if maps[x][y] != TREE {
		return 0
	}

	for v in 0..<distance {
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
			count += 1
		}
	}

	return count
}


isInRange :: proc(minInclusive, maxExclusive, number: int) -> bool {
	return number >= minInclusive && number < maxExclusive
}
