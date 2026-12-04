package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	barcodes := strings.Split(input, "\n")
	cost := exec(barcodes, charge)
	fmt.Println(cost)
}

func exec(b []string, f func(string) int) int {
	sum := 0
	for _, barcode := range b {
		sum += f(barcode)
	}
	return sum
}

func charge(barcode string) int {
	patterSize := countLetters(barcode)
	if patterSize < 2 {
		return 1
	}

	pattern := barcode[:patterSize]
	for !isGenerator(barcode, pattern) {
		patterSize++
		pattern = barcode[:patterSize]
	}

	return patterSize
}

func isGenerator(barcode string, instruction string) bool {
	cursor := 0
	currInstr := instruction
	for _, c := range barcode {
		pos := cursor % len(instruction)
		if rune(currInstr[pos]) == '?' {
			currInstr = currInstr[:pos] + string(c) + currInstr[pos+1:]
			cursor++
			continue
		}
		if c == '?' {
			cursor++
			continue
		}
		if c != rune(currInstr[pos]) {
			return false
		}
		cursor++
	}
	return true
}

func countLetters(barcode string) int {
	letters := make(map[rune]bool)
	for _, c := range barcode {
		if c != '?' {
			letters[c] = true
		}
	}
	return len(letters)
}
