package main

import (
	"log"
	"slices"
	"strconv"

	aoc "github.com/kzoltner/advent-of-code-2026/internal"
)

type Entry struct {
	Id    string
	Count int
}

func main() {
	lines, err := aoc.ReadLines("input.txt")
	// lines, err := aoc.ReadLines("example.txt")
	if err != nil {
		log.Fatal(err)
	}

	idMap := make(map[string]int)
	for _, line := range lines {
		idMap[line] = idMap[line] + 1
	}

	idList := make([]Entry, 0, len(idMap))
	for key, val := range idMap {
		idList = append(idList, Entry{
			Id: key, Count: val,
		})
	}

	slices.SortFunc(idList, func(a Entry, b Entry) int {
		// return b.Count - a.Count
		return a.Count - b.Count
	})

	if len(idList) >= 3 {
		result := int64(1)

		for k := range 3 {
			val, err := strconv.ParseInt(idList[k].Id, 10, 64)
			if err != nil {
				log.Fatalf("failed to parse %s to int: %v", idList[k].Id, err)
			}

			result *= val
		}

		log.Println("Result:")
		log.Println(result)

	} else {
		log.Fatal("idList not long enough")
	}
}
