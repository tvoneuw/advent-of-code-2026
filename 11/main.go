package main

import (
	_ "embed"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

var register map[string]int = make(map[string]int)

type Instr struct {
	result string
	op     func() int
	cond   func() bool
}

func main() {
	instrs := load(input)
	n := 507
	fmt.Println(execute(n, instrs))
}

func execute(n int, instrs []Instr) int {
	register["acc"] = n
	for _, instr := range instrs {
		if instr.cond() {
			register[instr.result] = instr.op()
		}
	}
	return register["acc"]
}

func load(in string) []Instr {
	lines := strings.Split(in, "\n")
	instrs := []Instr{}
	for _, line := range lines {
		// acc = acc + -3708702588235 if acc < -24898212155308
		// []
		r := regexp.MustCompile("^(?P<result>[a-zA-Z]*) = (?P<op>.*?)(?: if (?P<cond>.*))?$")
		m := r.FindStringSubmatch(line)

		instr := Instr{result: m[1]}
		compileCond(m[3], &instr)
		compileOp(m[2], &instr)
		instrs = append(instrs, instr)
	}
	return instrs
}

func compileCond(cond string, instr *Instr) {
	if cond == "" {
		instr.cond = func() bool { return true }
	} else {
		r := regexp.MustCompile("([a-zA-Z]*)* (?P<operand><|>) (?P<value>-?[0-9]*)")
		m := r.FindStringSubmatch(cond)

		val, _ := strconv.Atoi(m[3])
		switch m[2] {
		case "<":
			instr.cond = func() bool {
				return register[m[1]] < val
			}
		case ">":
			instr.cond = func() bool {
				return register[m[1]] > val
			}
		}
	}
}

func compileOp(op string, instr *Instr) {
	r := regexp.MustCompile("(?P<op1>-?[a-zA-Z0-9]*) (?P<operand>\\+|-) (?P<op2>-?[a-zA-Z0-9]*)")
	m := r.FindStringSubmatch(op)

	switch m[2] {
	case "+":
		instr.op = func() int {
			op1, err := strconv.Atoi(m[1])
			if err != nil {
				op1 = register[string(m[1])]
			}
			op2, err := strconv.Atoi(m[3])
			if err != nil {
				op2 = register[string(m[3])]
			}
			return op1 + op2
		}
	case "-":
		instr.op = func() int {
			op1, err := strconv.Atoi(m[1])
			if err != nil {
				op1 = register[string(m[1])]
			}
			op2, err := strconv.Atoi(m[3])
			if err != nil {
				op2 = register[string(m[3])]
			}
			return op1 - op2
		}
	}

}
