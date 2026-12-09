package main

import (
	"fmt"
	"log"

	aoc "github.com/kzoltner/advent-of-code-2026/internal"
)

type Direction struct {
	Row int
	Col int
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

func main() {
	SolvePart1()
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
