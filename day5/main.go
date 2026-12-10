package main

import (
	"log"
	"strings"

	aoc "github.com/kzoltner/advent-of-code-2026/internal"
)

type Node struct {
	ParentNode *Node

	ParentValue int64
	Level       int64

	Action ParameterizedButtonAction
	Value  int64
}

func main() {
	// SolvePart1()
	SolvePart2()
}

func SolvePart2() {
	lines, err := aoc.ReadLines("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	buttonInputs := strings.Split(lines[0], " ")

	zeroNode := &Node{
		ParentNode:  nil,
		ParentValue: 0,
		Action:      nil,
		Level:       0,
		Value:       0,
	}

	buttons := make([]ParameterizedButtonAction, 0, len(buttonInputs))
	for _, buttonInput := range buttonInputs {
		buttons = append(buttons, ParseToAction(buttonInput))
	}

	// walk the tree with bfs and calculate all values
	queue := []*Node{zeroNode}

	valueMap := map[int64]bool{}

	for {
		if len(queue) == 0 {
			break
		}

		next := queue[0]
		queue = queue[1:]

		if next.Level > 20 {
			continue
		}

		if next.Action != nil {
			next.Value = next.Action(next.ParentValue)
		} else {
			next.Value = 0 // just to always have the zero from zeroNode
		}

		_, ok := valueMap[next.Value]
		if ok {
			continue
		}

		if next.Value >= 10_000 {
			continue
		} else {
			valueMap[next.Value] = true
		}

		if next.ParentNode != nil && next.Value == 0 {
			continue
		}

		for _, button := range buttons {
			if button(next.Value) == next.Value {
				continue
			}

			queue = append(queue, &Node{
				ParentNode:  next,
				ParentValue: next.Value,
				Action:      button,
				Level:       next.Level + 1,
				Value:       0,
			})
		}
	}

	log.Println(valueMap)
	log.Println(len(valueMap))

	total := int64(0)

	for key, _ := range valueMap {
		total += key
	}

	log.Printf("Total: %d", total)
}

func SolvePart1() {
	lines, err := aoc.ReadLines("input.txt")

	if err != nil {
		log.Fatal(err)
	}

	buttonInputs := strings.Split(lines[0], " ")

	zeroNode := &Node{
		ParentValue: 0,
		Action:      nil,
		Level:       0,
		Value:       0,
	}

	buttons := make([]ParameterizedButtonAction, 0, len(buttonInputs))
	for _, buttonInput := range buttonInputs {
		buttons = append(buttons, ParseToAction(buttonInput))
	}

	// walk the tree with bfs and calculate all values
	queue := []*Node{zeroNode}

	valueMap := map[int64]bool{}

	for {
		if len(queue) == 0 {
			break
		}

		next := queue[0]
		queue = queue[1:]

		if next.Level > 3 {
			continue
		}

		if next.Action != nil {
			next.Value = next.Action(next.ParentValue)
			valueMap[next.Value] = true
		} else {
			valueMap[0] = true // just to always have the zero from zeroNode
		}

		for _, button := range buttons {
			queue = append(queue, &Node{
				ParentValue: next.Value,
				Action:      button,
				Level:       next.Level + 1,
				Value:       0,
			})
		}
	}

	log.Println(valueMap)

	total := int64(0)

	for key, _ := range valueMap {
		total += key
	}

	log.Printf("Total: %d", total)
}
