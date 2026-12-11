package main

import (
	"log"
	"math"
)

func main() {
	connections := ReadConnections("input.txt")

	nodes := make(map[int64][]int64)

	for _, connection := range connections {
		nodes[connection.Source] = append(nodes[connection.Source], connection.Targets...)

		for _, target := range connection.Targets {
			nodes[target] = append(nodes[target], connection.Source)
		}
	}

	edgePieces := make([]int64, 0, 4)

	for source, targets := range nodes {
		if len(targets) == 2 {
			edgePieces = append(edgePieces, source)
		}
	}

	if len(edgePieces) != 4 {
		log.Fatalf("Found %d edge pieces, expected only 4", len(edgePieces))
	}

	log.Println("Edge Pieces")
	log.Println(edgePieces)

	size := int64(math.Sqrt(float64(len(nodes))))
	log.Printf("Assume Grid of size %d", size)

	grid := make([][]int64, size)

	for idx := range size {
		grid[idx] = make([]int64, size)
	}

	grid[0][0] = edgePieces[0]

	firstBorder := FindPointsToNextEdge(nodes, edgePieces[0])
	copy(grid[0], firstBorder)

	log.Println(PrettyPrint(grid))

	startRow := 1
	startCol := 0

	list := []int64{}
	for _, direction := range FourDirections {
		list = append(list, GetFreeConnections(grid, nodes, startRow+direction.Row, startCol+direction.Col)...)
	}

	log.Println(list)
}
