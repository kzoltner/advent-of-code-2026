package main

import (
	"log"
	"slices"
	"strconv"
	"strings"

	aoc "github.com/kzoltner/advent-of-code-2026/internal"
)

type Connection struct {
	Source int64

	Targets []int64
}

type Direction struct {
	Row int
	Col int
}

var FourDirections = []Direction{
	{Row: 0, Col: +1},
	{Row: -1, Col: 0},
	{Row: 0, Col: -1},
	{Row: +1, Col: 0},
}

func ReadConnections(input string) []Connection {
	lines, err := aoc.ReadLines(input)
	if err != nil {
		log.Fatal(err)
	}

	connections := make([]Connection, 0, len(lines))

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		sourceString, targetString, ok := strings.Cut(line, "-")
		if !ok {
			panic("failed to cut input string")
		}

		source, err := strconv.ParseInt(sourceString, 10, 64)
		if err != nil {
			panic(err)
		}

		targetInputs := strings.SplitSeq(targetString, ",")
		targets := make([]int64, 0, 4)

		for targetInput := range targetInputs {
			target, err := strconv.ParseInt(targetInput, 10, 64)
			if err != nil {
				panic(err)
			}

			targets = append(targets, target)
		}

		connection := Connection{
			Source:  source,
			Targets: targets,
		}

		connections = append(connections, connection)
	}

	return connections
}

func FindPointsToNextEdge(nodes map[int64][]int64, startPoint int64) []int64 {
	curPoint := startPoint
	lastPoint := int64(0)
	nextPoint := int64(0)
	points := []int64{curPoint}

	count := 0
	for {
		count++
		if count > 100 {
			break
		}

		targets := nodes[curPoint]
		for _, target := range targets {
			if len(nodes[target]) > 3 {
				continue
			}

			if target == lastPoint {
				continue
			}

			nextPoint = target
			break
		}

		points = append(points, nextPoint)

		if len(nodes[nextPoint]) == 2 {
			break
		}

		lastPoint = curPoint
		curPoint = nextPoint
		nextPoint = 0
	}

	return points
}

func ReadPoint(grid [][]int64, row int, col int) int64 {
	height := len(grid)
	width := len(grid[0])

	if row < 0 || col < 0 || row >= height || col >= width {
		return 0
	}

	point := grid[row][col]
	log.Printf("%d %d -> %d", row, col, point)

	return point
}

func GetFreeConnections(grid [][]int64, nodes map[int64][]int64, row int, col int) []int64 {
	point := ReadPoint(grid, row, col)

	targets := nodes[point]

	for _, direction := range FourDirections {
		targetPoint := ReadPoint(grid, row+direction.Row, col+direction.Col)
		if targetPoint != 0 {
			targets = slices.DeleteFunc(targets, func(el int64) bool { return targetPoint == el })
		}
	}

	return targets
}
