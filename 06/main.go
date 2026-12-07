package main

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strings"
)

type coord struct {
	X int
	Y int
}

//go:embed input.txt
var input string

var m map[string][]string = make(map[string][]string)
var coords map[string]coord

func main() {
	loadNodes()
	fmt.Println(findCenter())
}

func loadNodes() {
	lines := strings.Split(input, "\n")
	for _, line := range lines {
		t := strings.Split(line, "-")
		n, c := t[0], t[1]
		conns := strings.Split(c, ",")
		for _, node := range conns {
			m[n] = append(m[n], node)
			m[node] = append(m[node], n)
		}
	}
}

func findCenter() string {
	cp := make(map[string][]string)
	maps.Copy(cp, m)
	for len(cp) > 1 {
		deleted := []string{}
		for node, conns := range cp {
			if len(conns) < 4 {
				delete(cp, node)
				deleted = append(deleted, node)
			}
		}
		deleteFromNeighbour(cp, deleted)
	}
	for el := range cp {
		return el
	}
	return ""
}

func deleteFromNeighbour(m map[string][]string, nodes []string) {
	for k, neighbour := range m {
		m[k] = slices.DeleteFunc(neighbour, func(s string) bool {
			return slices.Contains(nodes, s)
		})
	}
}

// func fillCoord(center string) {
// 	coords[center] = coord{X: 0, Y: 0}
// 	for _, neighbour := range()
// }
