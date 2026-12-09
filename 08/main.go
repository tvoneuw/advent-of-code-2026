package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type Pass struct {
	Seed   string
	Start  int
	Length int
}

func main() {
	p := load(input)
	fmt.Println(computePassword(p))
}

func load(input string) Pass {
	lines := strings.Split(input, "\n")
	start, _ := strconv.Atoi(strings.TrimPrefix(lines[1], "Password start: "))
	length, _ := strconv.Atoi(strings.TrimPrefix(lines[2], "Password length: "))
	return Pass{
		Seed:   strings.TrimPrefix(lines[0], "Seed: "),
		Start:  start,
		Length: length,
	}
}

func computePassword(p Pass) string {
	extendedSeed := p.Seed
	n := 1
	for len(extendedSeed) < p.Start+p.Length {
		extendedSeed = slicingStep(extendedSeed, n)
		n++
	}
	return extendedSeed[p.Start-n : p.Start-n+p.Length]
}

func step(seed string, n int) string {
	extend := seed[n-1 : 2*n-1]
	return seed + reverse(extend)
}

func slicingStep(seed string, n int) string {
	extend, sub := seed[0:n], seed[1:]
	return sub + reverse(extend)
}

func reverse(str string) (result string) {
	for _, v := range str {
		result = string(v) + result
	}
	return
}
