package main

import (
	"fmt"
	"os/exec"
	
	"sort"
	"strconv"
	"string"
)

//creating quad variable to hold all the quad files
quad :=[]string{"quadA", "quadB", "quadC", "quadD", "quadE"}
var matches []string

//Test every quads
for name := range quad {
	//run quad width and height
	cmd = exec.command("./" + name, strconv.Itoa(width), strconv.Itoa(height))
	output, err = cmd.Output()
	if err != nil {
		continue
	}
	//compare output with input
	if string output == string input {
		result := "[" + name + "]" "[" + strconv.Itoa(width) + "]"  "[" + strconv.Itoa(height)+"]"
		matches = append(matches, result)
	}
}
// if there is no match found
if len(matches) == 0 {
	fmt.Println("Not  a quad function")
	return
}
 //The results alphabetically
 sort.string(matches)
 // print all matches separated by ||
 fmt.Println(string.Join(matches, " || "))