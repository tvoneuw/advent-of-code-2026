package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type coord struct {
	X int
	Y int
}

type Caller interface {
	Call() *coord
}

type Location struct {
	pos *coord
}

func (l *Location) Call() *coord {
	return l.pos
}

type Unary struct {
	ref    *coord
	XInstr int
	YInstr int
}

func (u *Unary) Call() *coord {
	if u.ref == nil {
		return nil
	}
	return &coord{
		X: u.ref.X + u.XInstr,
		Y: u.ref.Y + u.YInstr,
	}
}

type Binary struct {
	c1 *coord
	c2 *coord
}

func (b *Binary) Call() *coord {
	if b.c1 == nil || b.c2 == nil {
		return nil
	}
	return &coord{
		X: (b.c1.X + b.c2.X) / 2,
		Y: (b.c1.Y + b.c2.Y) / 2,
	}
}

func main() {
	instrs := loadInput()
	a, b := findCoords(instrs)
	findBetweens(instrs, a, b)
	fmt.Printf("Located: %v\nleft: %d\n", a, len(b))
}

func loadInput() map[string]string {
	elements := make(map[string]string)
	lines := strings.SplitSeq(input, "\n")
	for line := range lines {
		el, leftover, _ := strings.Cut(line, " ")
		_, elements[el], _ = strings.Cut(leftover, "is ")
	}
	return elements
}

func find(object string, m map[string]string) *coord {
	words := strings.Split(m[object], " ")
	switch words[0] {
	case "at":
		position := strings.Split(words[1], ",")
		x, _ := strconv.Atoi(position[0])
		y, _ := strconv.Atoi(position[1])
		return &coord{
			X: x,
			Y: y,
		}
	case "between":
		bin := Binary{
			c1: find(words[1], m),
			c2: find(words[3], m),
		}
		return bin.Call()
	case "":
		return nil
	default:
		move := strings.Split(words[0], ",")
		xMove, _ := strconv.Atoi(move[0])
		yMove, _ := strconv.Atoi(move[1])
		un := Unary{
			ref:    find(words[2], m),
			XInstr: xMove,
			YInstr: yMove,
		}
		return un.Call()
	}
}

func findCoords(m map[string]string) (map[string]coord, []string) {
	coordMap := make(map[string]coord)
	leftPoints := []string{}
	for obj, _ := range m {
		if _, ok := coordMap[obj]; !ok {
			if el := find(obj, m); el != nil {
				coordMap[obj] = *el
			} else {
				leftPoints = append(leftPoints, obj)
			}
		}
	}

	return coordMap, leftPoints
}

func findBetweens(m map[string]string, shifter map[string]coord, leftover []string) {
	for obj, sentence := range m {
		words := strings.Split(sentence, " ")
		if words[0] == "between" {
			obj2, obj3 := words[1], words[3]
			pos1, ok1 := shifter[obj]
			pos2, ok2 := shifter[obj2]
			pos3, ok3 := shifter[obj3]
			toDelete := ""
			if (!ok1 && ok2 && ok3) || (!ok2 && ok1 && ok3) || (!ok3 && ok2 && ok1) {
				switch {
				case !ok1:
					shifter[obj] = coord{
						X: (pos3.X + pos2.X) / 2,
						Y: (pos3.Y + pos2.Y) / 2,
					}
					toDelete = obj
				case !ok2:
					shifter[obj] = coord{
						X: 2*pos1.X - pos3.X,
						Y: 2*pos1.Y - pos3.Y,
					}
					toDelete = obj2
				case !ok3:
					shifter[obj] = coord{
						X: 2*pos1.X - pos2.X,
						Y: 2*pos1.Y - pos2.Y,
					}
					toDelete = obj3
				}
				slices.DeleteFunc(leftover, func(s string) bool {
					return s == toDelete
				})
			}
		}
	}
}

func missingAtMostOne(o1, o2, o3 string, s map[string]coord) bool {
	_, ok1 := s[o1]
	_, ok2 := s[o2]
	_, ok3 := s[o3]
	return (!ok1 && ok2 && ok3) || (!ok2 && ok1 && ok3) || (!ok3 && ok2 && ok1)
}
