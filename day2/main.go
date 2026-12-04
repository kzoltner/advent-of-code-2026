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
	lines, err := aoc.ReadLines("input.txt")
	// lines, err := aoc.ReadLines("example.txt")
	if err != nil {
		log.Fatal(err)
	}

	distances := GetDistances()
	log.Println(distances)

	for _, line := range lines {
		SolvePart2(line)
		// SolveDay1(line)
	}
}

func GetKey(a rune, b rune) string {
	return string(a) + string(b)
}

type Entry struct {
	Letter rune
	Count  int
}

func SolvePart2(input string) {
	waypoints := make(map[rune]int)

	for _, letter := range input {
		waypoints[letter] = waypoints[letter] + 1
	}

	// add the first waypoint as well
	waypoints['r'] = waypoints['r'] + 1

	list := make([]Entry, 0, len(waypoints))
	var redEntry Entry
	for key, val := range waypoints {
		if key == 'r' {
			redEntry = Entry{
				Letter: key, Count: val,
			}
		} else {
			list = append(list, Entry{
				Letter: key, Count: val,
			})
		}
	}

	log.Println(redEntry)
	log.Println(list)

	// create permutations of list
	perms := Permutations(list)

	maximum := 0

	for _, perm := range perms {
		nextTotal := CalcTotalDistance(redEntry, perm)
		if nextTotal > maximum {
			maximum = nextTotal
		}
	}

	log.Printf("Maximum: %d", maximum)

}

// Permutations returns every ordering of the given entries.
func Permutations(items []Entry) [][]Entry {
	var result [][]Entry

	var permute func(k int)
	permute = func(k int) {
		if k == len(items) {
			// Copy, because items is mutated as we keep swapping
			perm := make([]Entry, len(items))
			copy(perm, items)
			result = append(result, perm)
			return
		}

		for i := k; i < len(items); i++ {
			items[k], items[i] = items[i], items[k] // choose
			permute(k + 1)                          // explore
			items[k], items[i] = items[i], items[k] // un-choose (backtrack)
		}
	}

	permute(0)
	return result
}

func CalcTotalDistance(redEntry Entry, items []Entry) int {
	total := 0

	total += (redEntry.Count - 1) * len(PATTERN)
	current := redEntry.Letter

	distances := GetDistances()

	log.Println("---")

	for _, item := range items {
		// add transition
		distKey := GetKey(current, item.Letter)
		log.Println(distKey)
		current = item.Letter
		total += distances[distKey]

		// add bulk
		total += (item.Count - 1) * len(PATTERN)
	}

	log.Printf("%d", total)
	log.Println("")

	return total
}

func SolvePart1(input string) {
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
