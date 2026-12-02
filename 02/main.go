package main

import (
	_ "embed"
	"fmt"
	"sort"
)

//go:embed input.txt
var input string

type walker func(string) int

const pattern = "roygbv"

func generatePatternList(p string) []string {
	l := make([]string, len(pattern)+1)

	for i, c := range pattern {
		if i == 0 {
			l[len(pattern)] = string(c)
		}
		l[i] = string(c)
	}

	return l
}

func generatePatternMap(p string) map[string]int {
	m := make(map[string]int)

	for i, c := range pattern {
		if i == 0 {
			m[string(c)] = len(pattern)
		} else {
			m[string(c)] = i
		}
	}

	return m
}

var intToColour []string = generatePatternList(pattern)
var colourToInt map[string]int = generatePatternMap(pattern)

func main() {
	waypoints := pattern
	program := robotJobStep(waypoints)

	newerInput := rearrange(input)
	result := execute(newerInput, program)
	fmt.Println(result)
}

func robotJobStep(input string) walker {
	path := input
	pathCursor := 0

	return func(waypoint string) int {
		stepNumber := 0
		for {
			pathCursor++
			stepNumber++
			if string(path[pathCursor%len(pattern)]) == waypoint {
				return stepNumber
			}
		}
	}
}

func execute(in string, w walker) int {
	res := 0
	for _, char := range in {
		res += w(string(char))
	}
	return res
}

func rearrange(input string) string {
	intInput := swapToInt(input)
	sort.Slice(intInput, func(i, j int) bool {
		return intInput[i] > intInput[j]
	})
	return swapToColour(intInput)
}

func swapToInt(input string) []int {
	var res []int
	for _, waypoint := range input {
		res = append(res, colourToInt[string(waypoint)])
	}
	return res
}

func swapToColour(t []int) string {
	res := ""
	for _, waypoint := range t {
		res += intToColour[waypoint]
	}
	return res
}
