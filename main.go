package main

import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// read everything from standard input
	input, _ := ioutil.ReadAll(os.Stdin)
	// If nothing was sent
	if len(input) == 0 {
		fmt.Println("Not a quad function")
		return
	}
	// Get width and hieght
	width, height := getSize(string(input))

	// if invalid size
	if width == 0 || height == 0 {
		fmt.Println("Not a quad function")
		return
	}

	//creating quad variable to hold all the quad files
	quad := []string{"quadA", "quadB", "quadC", "quadD", "quadE"}
	var matches []string

	// Test every quads
	for _, name := range quad {
		//run quad width and height
		cmd := exec.Command("./"+name, strconv.Itoa(width), strconv.Itoa(height))
		output, err := cmd.Output()
		if err != nil {
			continue
		}
		//compare output with input
		if string(output) == string(input) {
			result := "[" + name + "] [" + strconv.Itoa(width) + "] [" + strconv.Itoa(height) + "]"
			matches = append(matches, result)
		}
	}
	// if there is no match found
	if len(matches) == 0 {
		fmt.Println("Not a quad function")
		return
	}
	//The results alphabetically
	sort.Strings(matches)
	// print all matches separated by ||
	fmt.Println(strings.Join(matches, " || "))
}
func getSize(s string) (int, int) {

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
