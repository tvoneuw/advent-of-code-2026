package main

import (
	_ "embed"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string
var availableButtons map[button]behaviour = make(map[button]behaviour)

type button string
type behaviour func(int) int

func press(b button, screen int) int {
	return availableButtons[b](screen)
}

func main() {
	load(input)
	m := make(map[int]bool)
	in := []int{0}
	pressButtons(in, m)
	res := 0
	for k, _ := range m {
		res += k
	}
	fmt.Println(res)
}

func load(in string) {
	buttons := strings.Split(in, " ")
	for _, b := range buttons {
		content := strings.Trim(b, "[]")
		loadButton(content)
	}
}

func loadButton(b string) {
	var f behaviour
	switch {
	case regexp.MustCompile("bksp").MatchString(b):
		f = unary("/", 10)
	case regexp.MustCompile("oct").MatchString(b):
		f = func(n int) int {
			res, _ := strconv.Atoi(fmt.Sprintf("%o", n))
			return res
		}
	case regexp.MustCompile("[0-9]*->[0-9]*").MatchString(b):
		els := strings.Split(b, "->")
		intEls := make([]int, len(els))
		for i, el := range els {
			res, _ := strconv.Atoi(el)
			intEls[i] = res
		}
		f = binary("->", intEls[0], intEls[1])
	case regexp.MustCompile("/[0-9]*").MatchString(b):
		n, _ := strconv.Atoi(strings.TrimLeft(b, "/"))
		f = unary("/", n)
	case regexp.MustCompile("\\*[0-9]*").MatchString(b):
		n, _ := strconv.Atoi(strings.TrimLeft(b, "*"))
		f = unary("*", n)
	case regexp.MustCompile("[0-9]*").MatchString(b):
		number, _ := strconv.Atoi(b)
		f = func(n int) int {
			return n*int(math.Pow10(len(b))) + number
		}
	}
	availableButtons[button(b)] = f
}

func unary(op string, n int) behaviour {
	var f behaviour
	switch op {
	case "*":
		f = func(v int) int { return v * n }
	case "/":
		f = func(v int) int { return v / n }
	}
	return f
}

func binary(op string, a, b int) behaviour {
	var f behaviour
	switch op {
	case "->":
		f = func(v int) int {
			res, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(v), strconv.Itoa(a), strconv.Itoa(b)))
			return res
		}
	}
	return f
}

func pressXButtons(display int, s int, res map[int]bool) {
	if s < 1 {
		res[display] = true
		return
	}
	for _, f := range availableButtons {
		pressXButtons(f(display), s-1, res)
	}
}

func pressButtons(in []int, res map[int]bool) {
	for len(in) > 0 {
		v := in[0]
		in = in[1:]
		for _, f := range availableButtons {
			next := f(v)
			if _, ok := res[next]; !ok && next < 10000 {
				in = append(in, next)
				res[next] = true
			}
		}
	}
}
