package aoc

import (
	"bufio"
	"os"
)

func ReadLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return []string{}, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	result := []string{}

	for scanner.Scan() {
		result = append(result, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return []string{}, err
	}

	return result, nil
}

func ReadRuneGrid(path string) ([][]rune, error) {
	lines, err := ReadLines(path)
	if err != nil {
		return nil, err
	}

	result := make([][]rune, 0, len(lines))

	for row, line := range lines {
		if len(line) == 0 {
			continue
		}

		result = append(result, make([]rune, 0, len(line)))

		for _, letter := range line {
			result[row] = append(result[row], letter)
		}
	}

	return result, nil
}
