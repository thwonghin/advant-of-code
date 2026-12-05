package main

import "core:bufio"
import "core:fmt"
import "core:os"

ILLEGIBLE :: '?'

main :: proc() {
	result := 0

	if len(os.args) < 2 || (os.args[1] != "split" && os.args[1] != "merge") {
		fmt.eprintln("Usage: ./program <mode>; <mode> is either `split` or `merge`")
		os.exit(1)
	}

	scanner: bufio.Scanner
	bufio.scanner_init(&scanner, os.to_reader(os.stdin))
	defer bufio.scanner_destroy(&scanner)

	if os.args[1] == "split" {
		for bufio.scanner_scan(&scanner) {
			barcode := bufio.scanner_bytes(&scanner)
			instructionLength := findInstruction(barcode)
			result += instructionLength
		}
	} else if os.args[1] == "merge" {
		barcode: [dynamic]byte
		defer delete(barcode)
		for bufio.scanner_scan(&scanner) {
			append(&barcode, ..bufio.scanner_bytes(&scanner))
		}
		instructionLength := findInstruction(barcode[:])
		result += instructionLength
	}


	if err := bufio.scanner_error(&scanner); err != nil {
        fmt.eprintln("error:", err)
    }

    fmt.printfln("Answer: %d", result)
}

findInstruction :: proc(barcode: []byte) -> int{
	barcodeLen := len(barcode)

	for length in 1..<len(barcode) {
		if splitAndCheck(barcode, length) {
			return length
		}
	}

	return barcodeLen
}

splitAndCheck :: proc (barcode: []byte, length: int) -> bool {
	barcodeLen := len(barcode)
	parts := (len(barcode) + length - 1) / length // Rounding up
	firstPart := barcode[:length]
	for j in 0..<length {
		expectedColor := firstPart[j]
		for i in 1..<parts {
			index := i * length + j
			if index >= barcodeLen {
				continue
			}
			if expectedColor == ILLEGIBLE {
				expectedColor = barcode[index]
			} else if barcode[index] == ILLEGIBLE {
				continue
			} else if expectedColor != barcode[index] {
				return false
			}
		}
	}

	return true
}
