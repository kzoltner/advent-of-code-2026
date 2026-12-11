package main

import (
	"fmt"
	"strconv"
	"strings"
)

func PrettyPrint(grid [][]int64) string {
	// Column widths = widest value in each column
	var widths []int
	for _, row := range grid {
		for j, v := range row {
			w := len(strconv.FormatInt(v, 10))
			if j >= len(widths) {
				widths = append(widths, w)
			} else if w > widths[j] {
				widths[j] = w
			}
		}
	}

	var sb strings.Builder
	sb.WriteString("\n")
	for _, row := range grid {
		sb.WriteString("[")
		for j, v := range row {
			if j > 0 {
				sb.WriteString(", ")
			}
			fmt.Fprintf(&sb, "%*d", widths[j], v)
		}
		sb.WriteString("]\n")
	}
	return sb.String()
}
