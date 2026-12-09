package main

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"

	aoc "github.com/kzoltner/advent-of-code-2026/internal"
)

type Direction struct {
	Row int
	Col int
}

type Position struct {
	Row int
	Col int
}

type Square struct {
	UpperLeft  Position
	UpperRight Position
	LowerLeft  Position
	LowerRight Position
}

func GetSquareKey(sq Square) string {
	positions := []Position{
		sq.UpperLeft,
		sq.UpperRight,
		sq.LowerLeft,
		sq.LowerRight,
	}

	slices.SortFunc(positions, func(a Position, b Position) int {
		if a.Row != b.Row {
			return b.Row - a.Row
		}

		return b.Col - a.Col
	})

	var sb strings.Builder

	for _, pos := range positions {
		fmt.Fprintf(&sb, "[%d,%d]", pos.Row, pos.Col)
	}

	return sb.String()
}

func Read(grid [][]rune, row int, col int) (rune, error) {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return 0, fmt.Errorf("grid cannot be empty")
	}

	height := len(grid)
	width := len(grid[0])

	if row < 0 || col < 0 || row >= height || col >= width {
		return 0, fmt.Errorf("out of range: %d | %d not within the bounds of 0 | 0 to %d | %d", row, col, height-1, width-1)
	}

	return grid[row][col], nil
}

func CheckSquare(grid [][]rune, startRow int, startCol int, distance int) error {
	if distance < 1 {
		return fmt.Errorf("distance cannot be below 1")
	}

	directions := []Direction{
		{Row: 0, Col: +1},
		{Row: +1, Col: 0},
		{Row: +1, Col: +1},
	}

	for _, direction := range directions {
		row := (startRow + distance*direction.Row)
		col := (startCol + distance*direction.Col)

		letter, err := Read(grid, row, col)
		if err != nil {
			return fmt.Errorf("no rect: failed to read position %d | %d", row, col)
		}

		if letter != '#' {
			return fmt.Errorf("no rect: non-# on %d | %d", row, col)
		}
	}

	return nil
}

func GetDistance(a Position, b Position) float64 {
	rowDist := math.Pow(float64(b.Row-a.Row), 2.0)
	colDist := math.Pow(float64(b.Col-a.Col), 2.0)

	result := math.Sqrt(rowDist + colDist)

	return result
}

func GetDirection(a Position, b Position) Direction {
	direction := Direction{
		Row: b.Row - a.Row,
		Col: b.Col - a.Col,
	}

	return direction
}

func RotateClockwise(p Direction) Direction {
	return Direction{
		Row: -p.Col,
		Col: p.Row,
	}

}

func RotateCounterclockwise(p Direction) Direction {
	return Direction{
		Row: p.Col,
		Col: -p.Row,
	}
}

func main() {
	// SolvePart1()
	SolvePart2()
}

func SolvePart1() {
	grid, err := aoc.ReadRuneGrid("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	// gridHeight := len(grid)
	gridWidth := len(grid[0])

	total := 0

	for row, line := range grid {
		for col, letter := range line {
			if letter == '#' {
				for k := col; k <= gridWidth; k++ {
					if err := CheckSquare(grid, row, col, k-col); err != nil {
						continue
					}

					total++
				}
			}
		}
	}

	log.Printf("Total: %d", total)
}

func SolvePart2() {
	grid, err := aoc.ReadRuneGrid("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	gridSize := len(grid) * len(grid[0])

	// read all positions
	positions := make([]Position, 0, gridSize)
	for row, line := range grid {
		for col, letter := range line {
			if letter == '#' {
				positions = append(positions, Position{Row: row, Col: col})
			}
		}
	}

	squareCandidates := []Square{}

	for sourceIdx, sourcePosition := range positions {
		for targetIdx, targetPosition := range positions {
			if sourceIdx == targetIdx {
				continue
			}

			sourceToTarget := GetDirection(sourcePosition, targetPosition)
			targetToSource := GetDirection(targetPosition, sourcePosition)

			sourceToTargetClockwise := RotateClockwise(sourceToTarget)
			StTRow := sourcePosition.Row + sourceToTargetClockwise.Row
			StTCol := sourcePosition.Col + sourceToTargetClockwise.Col

			letter, err := Read(grid, StTRow, StTCol)
			if err == nil && letter == '#' {
				// found a third part of the square, need to check the last point
				// by using the ccw rotation on the direction from target to source
				targetToSourceCounterclockwise := RotateCounterclockwise(targetToSource)
				TtSRow := targetPosition.Row + targetToSourceCounterclockwise.Row
				TtSCol := targetPosition.Col + targetToSourceCounterclockwise.Col

				letter, err := Read(grid, TtSRow, TtSCol)
				if err == nil && letter == '#' {
					squareCandidates = append(squareCandidates, Square{
						UpperLeft:  sourcePosition,
						UpperRight: targetPosition,
						LowerLeft: Position{
							Row: StTRow, Col: StTCol,
						},
						LowerRight: Position{
							Row: TtSRow, Col: TtSCol,
						},
					})
				}
			}

			ccwDirection := RotateCounterclockwise(sourceToTarget)

			StTRow = sourcePosition.Row + ccwDirection.Row
			StTCol = sourcePosition.Col + ccwDirection.Col

			letter, err = Read(grid, StTRow, StTCol)
			if err == nil && letter == '#' {
				// found a third part of the square, need to check the last point
				// by using the ccw rotation on the direction from target to source
				targetToSourceClockwise := RotateClockwise(targetToSource)
				TtSRow := targetPosition.Row + targetToSourceClockwise.Row
				TtSCol := targetPosition.Col + targetToSourceClockwise.Col

				letter, err := Read(grid, TtSRow, TtSCol)
				if err == nil && letter == '#' {
					squareCandidates = append(squareCandidates, Square{
						UpperLeft:  sourcePosition,
						UpperRight: targetPosition,
						LowerLeft: Position{
							Row: StTRow, Col: StTCol,
						},
						LowerRight: Position{
							Row: TtSRow, Col: TtSCol,
						},
					})
				}
			}
		}
	}

	log.Printf("Found %d candidates", len(squareCandidates))
	log.Println(squareCandidates)

	// uniquify list of candidate
	squares := make(map[string]bool, len(squareCandidates))

	for _, candidate := range squareCandidates {
		key := GetSquareKey(candidate)
		log.Println(key)
		squares[key] = true
	}

	log.Printf("Total: %d", len(squares))
}
