package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	counters := parse(input)
	mostC := registerN(counters, findWorstKey, 3)
	answer := multiply(mostC)
	fmt.Printf("Multiplying %v together, we got: %v", mostC, answer)
}

func parse(input string) map[string]int {
	lines := strings.Split(input, "\n")
	result := make(map[string]int)

	for _, l := range lines {
		if _, ok := result[l]; !ok {
			result[l] = 0
		}
		result[l]++
	}
	return result
}

func registerN(m map[string]int, f func(map[string]int) int, n int) []int {
	var result []int
	for range n {
		result = append(result, f(m))
	}
	return result
}

func findBestKey(m map[string]int) int {
	var bestK string
	var bestV int
	for k, v := range m {
		if v > bestV {
			bestK, bestV = k, v
		}
	}
	m[bestK] = 0
	key, _ := strconv.ParseInt(bestK, 10, 64)
	return int(key)
}

func findWorstKey(m map[string]int) int {
	var bestK string
	var bestV int = 1 << 62
	for k, v := range m {
		if v < bestV && v > -1 {
			bestK, bestV = k, v
		}
	}
	m[bestK] = -1
	key, _ := strconv.ParseInt(bestK, 10, 64)
	return int(key)
}

func multiply(s []int) int {
	result := 1
	for _, v := range s {
		result *= v
	}
	return result
}
