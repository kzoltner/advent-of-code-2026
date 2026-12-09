package main

import (
	"log"
	"strings"

	aoc "github.com/kzoltner/advent-of-code-2026/internal"
)

func GetChunks(line string, chunkSize int) []string {
	chunks := make([][]rune, 0, len(line))

	chunk := make([]rune, 0, chunkSize)
	for _, letter := range line {
		chunk = append(chunk, letter)

		if len(chunk) == chunkSize {
			chunks = append(chunks, chunk)
			chunk = make([]rune, 0, chunkSize)
		}
	}

	if len(chunk) > 0 {
		for k := len(chunk); k < chunkSize; k++ {
			chunk = append(chunk, '?')
		}
		chunks = append(chunks, chunk)
	}

	stringChunks := make([]string, 0, len(chunks))
	for _, item := range chunks {
		stringChunks = append(stringChunks, string(item))
	}

	return stringChunks
}

func AreChunksEqual(firstChunk string, secondChunk string) bool {
	for firstIdx, firstLetter := range firstChunk {
		secondLetter := []rune(secondChunk)[firstIdx]

		if firstLetter == '?' || secondLetter == '?' {
			continue
		}

		if firstLetter != secondLetter {
			return false
		}
	}

	return true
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

	var sb strings.Builder

	for _, line := range lines {
		sb.WriteString(line)
	}

	barcode := sb.String()

	total := SolveLine(barcode)

	log.Printf("Total: %d", total)
}

func SolvePart1() {
	lines, err := aoc.ReadLines("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	total := 0

	for _, line := range lines {
		total += SolveLine(line)
	}

	log.Printf("Total: %d", total)
}

func SolveLine(line string) int {
	if len(line) == 0 {
		return 0
	}

	if len(line) == 1 {
		return 1
	}

	for size := 1; size <= len(line); size++ {
		chunks := GetChunks(line, size)

		allEqual := true

		for firstIdx, firstChunk := range chunks {
			for secondIdx := firstIdx + 1; secondIdx < len(chunks); secondIdx++ {
				secondChunk := chunks[secondIdx]
				if !AreChunksEqual(firstChunk, secondChunk) {
					allEqual = false
					break
				}
			}

			if !allEqual {
				break
			}
		}

		if allEqual {
			log.Printf("Found Size: %d", size)
			return size
		}
	}

	return 0
}
