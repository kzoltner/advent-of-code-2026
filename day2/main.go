package main

import (
	"log"

	aoc "github.com/kzoltner/advent-of-code-2026/internal"
)

const PATTERN = "roygbv"

func GetDistances() map[string]int {
	distances := make(map[string]int)

	for firstIdx, firstLetter := range PATTERN {
		for secondIdx, secondLetter := range PATTERN {
			key := string(firstLetter) + string(secondLetter)

			if firstIdx == secondIdx {
				distances[key] = len(PATTERN)
			} else {
				delta := secondIdx - firstIdx

				if delta >= 0 {
					distances[key] = delta
				} else {
					// delta is negative!
					distances[key] = len(PATTERN) + delta
				}
			}
		}
	}

	return distances
}

func main() {
	lines, err := aoc.ReadLines("example.txt")
	// lines, err := aoc.ReadLines("example.txt")
	if err != nil {
		log.Fatal(err)
	}

	distances := GetDistances()
	log.Println(distances)

	for _, line := range lines {
		CountWaypoints(line)
		// CalculateAndPrintDistance(line)
	}
}

func CountWaypoints(input string) {
	waypoints := make(map[rune]int)

	for _, letter := range input {
		waypoints[letter] = waypoints[letter] + 1
	}

	waypoints['r'] = waypoints['r'] + 1

	
}

func CalculateAndPrintDistance(input string) {
	lastWaypoint := rune('r')

	distances := GetDistances()
	total := 0

	for _, letter := range input {
		key := string(lastWaypoint) + string(letter)

		distance, ok := distances[key]
		if !ok {
			log.Fatalf("Failed to find key %s in distance map", key)
		}

		total += distance

		lastWaypoint = letter
	}

	log.Printf("Total Distance: %d", total)
}
