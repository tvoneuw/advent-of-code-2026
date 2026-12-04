package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type coord [2]int
type vec [2]int

var treeMap [][]bool = parseMap(input)

func main() {
	res := execute()

	fmt.Println(res)
}

func parseMap(input string) [][]bool {
	lines := strings.Split(input, "\n")
	res := make([][]bool, len(lines))

	for x, line := range lines {
		lineContent := make([]bool, len(line))
		for y, el := range line {
			lineContent[y] = el == '#'
		}
		res[x] = lineContent
	}

	return res
}

func execute() int {
	res := 0
	for x, line := range treeMap {
		for y, el := range line {
			if !el {
				continue
			}
			pivot := coord{x, y}
			ynst := electCandidates(pivot)
			for _, c := range ynst {
				if isSquare(pivot, c) {
					res++
				}
			}
		}
	}
	return res
}

func electCandidates(p coord) []coord {
	var res []coord
	for x := p[0]; x < len(treeMap); x++ {
		for y := p[1]; y < len(treeMap[p[0]]); y++ {
			if treeMap[x][y] {
				res = append(res, coord{x, y})
			}
		}
	}
	return res
}

func isSquare(p coord, c coord) bool {
	if p == c {
		return false
	}
	if p[0] == c[0] || p[1] == c[1] {
		return isStandardSquare(p, c)
	}
	return isRotatedSquare(p, c)
}

func isStandardSquare(p coord, c coord) bool {
	if p[1] >= c[1] {
		return false
	}
	v := vec{c[0] - p[0], c[1] - p[1]}

	pP := coord{p[0] + v[1], p[1] + v[0]}
	cP := coord{c[0] + v[1], c[1] + v[0]}
	if pP[0] > len(treeMap)-1 || pP[1] > len(treeMap)-1 || cP[0] > len(treeMap)-1 || cP[1] > len(treeMap)-1 || pP[0] < 0 || pP[1] < 0 || cP[0] < 0 || cP[1] < 0 {
		return false
	}
	return (treeMap[pP[0]][pP[1]] && treeMap[cP[0]][cP[1]])
}

func isRotatedSquare(p coord, c coord) bool {
	v := vec{c[0] - p[0], c[1] - p[1]}

	pP := coord{p[0] - v[1], p[1] + v[0]}
	cP := coord{c[0] - v[1], c[1] + v[0]}
	if pP[0] > len(treeMap)-1 || pP[1] > len(treeMap)-1 || cP[0] > len(treeMap)-1 || cP[1] > len(treeMap)-1 || pP[0] < 0 || pP[1] < 0 || cP[0] < 0 || cP[1] < 0 {
		return false
	}
	return (treeMap[pP[0]][pP[1]] && treeMap[cP[0]][cP[1]])
}
