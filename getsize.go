package main

import "strings"

func getsize(s string) (int, int) {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	height := len(lines)

	if height == 0 {
		return 0, 0
	}

	width := len(lines[0])

	for _, line := range lines {
		if len(line) != width {
			return 0, 0
		}
	}
	return width, height
}
